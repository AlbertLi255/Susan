import type { ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ErrorEvent } from "@/gotypes";
import { DisplayLogin } from "./DisplayLogin";

const mocks = vi.hoisted(() => ({
  begin: vi.fn(),
  reset: vi.fn(),
  isAllowed: vi.fn(),
  status: null as { state: string; user_code?: string; error?: string } | null,
  error: null as string | null,
}));

vi.mock("@/api", () => ({
  isAllowedLoginVerificationUrl: mocks.isAllowed,
}));

vi.mock("@/hooks/useUser", () => ({
  useUser: () => ({ isAuthenticated: false }),
}));

vi.mock("@/hooks/useDeviceSignin", () => ({
  useDeviceSignin: () => ({
    begin: mocks.begin,
    reset: mocks.reset,
    status: mocks.status,
    error: mocks.error,
    isPending: mocks.status?.state === "pending",
  }),
}));

vi.mock("@/components/ui/display", () => ({
  Display: ({
    message,
    action,
    children,
  }: {
    message: string;
    action?: { label: string; onClick?: () => void };
    children?: ReactNode;
  }) => (
    <div>
      <span>{message}</span>
      {action && (
        <button type="button" onClick={action.onClick}>
          {action.label}
        </button>
      )}
      {children}
    </div>
  ),
}));

describe("DisplayLogin", () => {
  beforeEach(() => {
    mocks.begin.mockReset();
    mocks.reset.mockReset();
    mocks.isAllowed.mockReset();
    mocks.status = null;
    mocks.error = null;
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("shows an error alert and resets polling when the verification URL host is rejected", async () => {
    const open = vi.fn();
    vi.stubGlobal("window", { open, openURL: undefined });
    mocks.begin.mockResolvedValue({
      state: "pending",
      user_code: "ABCD-EFGH",
      verification_uri_complete: "https://evil.example/device?user_code=ABCD",
    });
    mocks.isAllowed.mockReturnValue(false);

    let renderer: ReactTestRenderer | undefined;
    try {
      await act(async () => {
        renderer = create(
          <DisplayLogin
            error={
              new ErrorEvent({
                eventName: "error",
                error: "unauthorized",
                code: "cloud_unauthorized",
              })
            }
          />,
        );
      });

      const button = renderer!.root.findByType("button");
      await act(async () => {
        await button.props.onClick();
      });

      expect(mocks.reset).toHaveBeenCalledOnce();
      expect(open).not.toHaveBeenCalled();
      const alert = renderer!.root.findByProps({ role: "alert" });
      expect(alert.children).toEqual(["Sign-in link host is not allowed"]);
    } finally {
      await act(async () => renderer?.unmount());
    }
  });

  it.each([
    ["hook reports an error", "Could not reach Susan platform"],
    [
      "begin rejects unexpectedly",
      "Unable to start sign in. Please try again.",
    ],
  ])("shows an alert when %s", async (scenario, message) => {
    const open = vi.fn();
    vi.stubGlobal("window", { open, openURL: undefined });
    if (scenario === "hook reports an error") {
      mocks.error = message;
      mocks.begin.mockResolvedValue(null);
    } else {
      mocks.begin.mockRejectedValue(new Error("Unexpected failure"));
    }

    let renderer: ReactTestRenderer | undefined;
    try {
      await act(async () => {
        renderer = create(
          <DisplayLogin
            error={
              new ErrorEvent({
                eventName: "error",
                error: "unauthorized",
                code: "cloud_unauthorized",
              })
            }
          />,
        );
      });
      await act(async () => {
        await renderer!.root.findByType("button").props.onClick();
      });
      expect(open).not.toHaveBeenCalled();
      expect(renderer!.root.findByProps({ role: "alert" }).children).toEqual([
        message,
      ]);
    } finally {
      await act(async () => renderer?.unmount());
    }
  });
});
