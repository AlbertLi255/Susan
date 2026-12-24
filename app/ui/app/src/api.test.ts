import { afterEach, describe, expect, it, vi } from "vitest";
const { listModels } = vi.hoisted(() => ({ listModels: vi.fn() }));
vi.mock("./lib/susan-client", () => ({
  ollamaClient: { list: listModels },
}));

import {
  disconnectUser,
  fetchConnectUrl,
  getClaudeDesktopAvailableModels,
  getClaudeDesktopModelsSettings,
  getCodexDesktopModelsSettings,
  getDeviceSigninStatus,
  getIntegrationStatuses,
  isAllowedLoginVerificationUrl,
  startDeviceSignin,
  withLaunchParam,
} from "./api";

describe("desktop model settings", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("requests summaries and catalogs through the configured API server", async () => {
    const response = { settings: { selected: ["saved-model"] } };
    const fetch = vi
      .fn()
      .mockResolvedValue(new Response(JSON.stringify(response)));
    vi.stubGlobal("fetch", fetch);
    await expect(getCodexDesktopModelsSettings(false)).resolves.toEqual(
      response,
    );
    expect(fetch).toHaveBeenLastCalledWith(
      "http://127.0.0.1:3001/api/v1/integrations/chatgpt/models?catalog=false",
      { signal: undefined },
    );
    fetch.mockResolvedValue(new Response(JSON.stringify({ installed: true })));
    const controller = new AbortController();
    await expect(
      getClaudeDesktopModelsSettings(true, controller.signal),
    ).resolves.toEqual({ installed: true });
    expect(fetch).toHaveBeenLastCalledWith(
      "http://127.0.0.1:3001/api/v1/integrations/claude-desktop/models?catalog=true",
      { signal: controller.signal },
    );
  });

  it("rejects failed discovery responses", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response("timed out", { status: 504 })),
    );
    await expect(getCodexDesktopModelsSettings(true)).rejects.toThrow("504");
  });
});

describe("fetchConnectUrl", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("starts device flow instead of reading signin_url from /api/me", async () => {
    const fetch = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          state: "pending",
          user_code: "K7PX-3MQD",
          verification_uri_complete:
            "http://localhost:3000/device?user_code=K7PX-3MQD",
        }),
        { status: 200 },
      ),
    );
    vi.stubGlobal("fetch", fetch);

    await expect(fetchConnectUrl()).resolves.toBe(
      "http://localhost:3000/device?user_code=K7PX-3MQD&launch=true",
    );
    expect(fetch).toHaveBeenCalledWith(
      "http://127.0.0.1:3001/api/signin/device",
      expect.objectContaining({ method: "POST" }),
    );
  });

  it.each([null, {}, { state: "unknown" }])(
    "rejects a malformed device sign-in response (%j)",
    async (body) => {
      vi.stubGlobal(
        "fetch",
        vi.fn().mockResolvedValue(new Response(JSON.stringify(body))),
      );
      await expect(fetchConnectUrl()).rejects.toThrow(
        "Invalid device sign-in response",
      );
    },
  );

  it("reports a missing verification link", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response('{"state":"pending"}')),
    );
    await expect(fetchConnectUrl()).rejects.toThrow(
      "Failed to fetch connect URL",
    );
  });
});

describe("device sign-in verification links", () => {
  afterEach(() => vi.unstubAllGlobals());

  it.each(["authorized", "denied", "pending"])(
    "strips both URLs and reports a security error for %s",
    async (state) => {
      vi.stubGlobal(
        "fetch",
        vi.fn().mockResolvedValue(
          new Response(
            JSON.stringify({
              state,
              verification_uri: "https://evil.example/device",
              verification_uri_complete:
                "http://localhost:3000/device?user_code=test",
              error: "Previous status message",
            }),
          ),
        ),
      );
      await expect(getDeviceSigninStatus()).resolves.toMatchObject({
        state: "failed",
        verification_uri: undefined,
        verification_uri_complete: undefined,
        error: "Sign-in link host is not allowed",
      });
    },
  );

  it("tags an allowed base verification URL for Desktop", async () => {
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValue(
          new Response(
            '{"state":"pending","verification_uri":"http://localhost:3000/device"}',
          ),
        ),
    );
    await expect(startDeviceSignin()).resolves.toMatchObject({
      state: "pending",
      verification_uri: "http://localhost:3000/device?launch=true",
    });
  });
});

describe("disconnectUser", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("revokes the current device on sign out", async () => {
    const fetch = vi.fn().mockResolvedValue(new Response("{}", { status: 200 }));
    vi.stubGlobal("fetch", fetch);

    await disconnectUser();

    expect(fetch).toHaveBeenCalledWith(
      "http://127.0.0.1:3001/api/signout",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ revoke: true }),
      }),
    );
  });
});

describe("isAllowedLoginVerificationUrl", () => {
  it("allows the configured Susan host and local debug hosts", () => {
    expect(
      isAllowedLoginVerificationUrl(
        "https://www.hisusan.cn/device?user_code=K7PX-3MQD",
      ),
    ).toBe(true);
    expect(
      isAllowedLoginVerificationUrl(
        "http://localhost:3000/device?user_code=K7PX-3MQD",
      ),
    ).toBe(true);
    expect(
      isAllowedLoginVerificationUrl(
        "http://127.0.0.1:8000/device?user_code=K7PX-3MQD",
      ),
    ).toBe(true);
  });

  it("rejects unexpected hosts", () => {
    expect(
      isAllowedLoginVerificationUrl("https://evil.example/device?user_code=x"),
    ).toBe(false);
    expect(isAllowedLoginVerificationUrl("https://ollama.com/signin")).toBe(
      false,
    );
  });

  it("uses runtime injected hosts when present", () => {
    const prevWindow = (globalThis as { window?: Window }).window;
    (globalThis as { window?: Partial<Window> }).window = {
      __SUSAN_ALLOWED_VERIFICATION_HOSTS__: [
        "api.custom.example",
        "portal.custom.example",
      ],
    };
    try {
      expect(
        isAllowedLoginVerificationUrl(
          "https://api.custom.example/device?user_code=K7PX-3MQD",
        ),
      ).toBe(true);
      expect(
        isAllowedLoginVerificationUrl(
          "https://www.hisusan.cn/device?user_code=K7PX-3MQD",
        ),
      ).toBe(false);
      expect(
        isAllowedLoginVerificationUrl("http://127.0.0.1:3000/device?user_code=x"),
      ).toBe(true);
    } finally {
      (globalThis as { window?: Window }).window = prevWindow;
    }
  });
});

describe("withLaunchParam", () => {
  it("tags a device link as Desktop-originated", () => {
    expect(
      withLaunchParam("http://localhost:3000/device?user_code=K7PX-3MQD"),
    ).toBe("http://localhost:3000/device?user_code=K7PX-3MQD&launch=true");
  });

  it("leaves non-URL input untouched", () => {
    expect(withLaunchParam("not a url")).toBe("not a url");
  });
});

describe("getIntegrationStatuses", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("returns desktop and launcher integration metadata", async () => {
    const fetch = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify([
          {
            id: "claude-desktop",
            name: "Claude",
            description: "Use Susan models in Claude Desktop",
            installed: true,
          },
          {
            id: "opencode",
            name: "OpenCode",
            description: "Open-source coding agent",
            command: "susan launch opencode",
          },
        ]),
        { status: 200 },
      ),
    );
    vi.stubGlobal("fetch", fetch);

    await expect(getIntegrationStatuses()).resolves.toEqual([
      {
        id: "claude-desktop",
        name: "Claude",
        description: "Use Susan models in Claude Desktop",
        installed: true,
      },
      {
        id: "opencode",
        name: "OpenCode",
        description: "Open-source coding agent",
        command: "susan launch opencode",
      },
    ]);
    expect(fetch).toHaveBeenCalledWith(
      "http://127.0.0.1:3001/api/v1/integrations",
    );
  });
});

describe("getClaudeDesktopAvailableModels", () => {
  afterEach(() => {
    listModels.mockReset();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("returns installed local models while pruning remote entries", async () => {
    listModels.mockResolvedValue({
      models: [
        { name: "llama3.2:latest", digest: "local" },
        {
          name: "remote-placeholder",
          digest: "remote",
          remote_host: "https://susan.com",
        },
      ],
    });
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);

    const models = await getClaudeDesktopAvailableModels();

    expect(models.map((model) => model.model)).toEqual(["llama3.2"]);
    expect(fetch).not.toHaveBeenCalled();
  });

  it("does not request cloud models when they are unavailable to the user", async () => {
    listModels.mockResolvedValue({
      models: [
        { name: "qwen3:8b", digest: "local" },
        { name: "deepseek-v4-flash:cloud", digest: "cached-cloud" },
        { name: "gemma4:31b-cloud", digest: "legacy-cached-cloud" },
      ],
    });
    const fetch = vi.fn();
    vi.stubGlobal("fetch", fetch);

    const models = await getClaudeDesktopAvailableModels();

    expect(models.map((model) => model.model)).toEqual(["qwen3:8b"]);
    expect(fetch).not.toHaveBeenCalled();
  });

  it("loads the account cloud list in parallel when Cloud is available", async () => {
    listModels.mockResolvedValue({
      models: [{ name: "qwen3:8b", digest: "local" }],
    });
    const fetch = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          models: [
            { name: "glm-5.2", digest: "cloud" },
            { name: "gemma4:31b-cloud", digest: "legacy-cloud" },
            { name: "qwen3:8b", digest: "cloud-duplicate" },
          ],
        }),
      ),
    );
    vi.stubGlobal("fetch", fetch);

    const models = await getClaudeDesktopAvailableModels(true);

    expect(models.map((model) => model.model)).toEqual([
      "qwen3:8b",
      "glm-5.2:cloud",
      "gemma4:31b-cloud",
    ]);
    expect(fetch).toHaveBeenCalledWith(
      "http://127.0.0.1:3001/api/v1/models/cloud",
    );
  });

  it("keeps local models when the account cloud list fails", async () => {
    listModels.mockResolvedValue({
      models: [{ name: "qwen3:8b", digest: "local" }],
    });
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("offline")));

    const models = await getClaudeDesktopAvailableModels(true);

    expect(models.map((model) => model.model)).toEqual(["qwen3:8b"]);
  });
});
