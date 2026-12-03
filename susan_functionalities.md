# Susan functionalities / Susan 功能清单

This file is the client-side rebuild list for Susan. Susan is a secondary product on the open-source project [Ollama](https://github.com/ollama/ollama). Start from Ollama commit `c2b7368d` and apply everything in sections 3 through 6. That produces the Susan behavior that exists in this repository today, including the HTTP calls this client makes to a Susan platform.

The platform service itself (accounts, web pages, billing storage, cloud GPU runtime) is out of scope. This file records only the request and response fields the Susan client sends and expects.

本文件是 Susan 客户端的重做清单。Susan 是开源项目 [Ollama](https://github.com/ollama/ollama) 上的二次产品。从 Ollama 提交 `c2b7368d` 开始，做完第 3 节到第 6 节，就得到本仓库今天已经有的 Susan 行为，包括这个客户端发给 Susan 平台的 HTTP 调用。

平台服务本身（账号存储、网页、计费库、云端 GPU 运行时）不在范围内。本文件只记录 Susan 客户端发出和期待的请求、响应字段。

Comparison date: 2 December 2026.

对照日期：2026 年 12 月 2 日。

## 1. How to read this list / 如何阅读

**English**

| Status | Meaning |
|---|---|
| In this repo | Implemented in the Susan client (CLI, desktop app, local daemon). |
| Client contract | HTTP the daemon sends to `{SUSAN_CLOUD_HOST}`. The server that answers it is not specified here. |
| Not in this client | Decided later, or still an Ollama name in this tree. Do not add it when matching today's Susan. |

Section 7 names the Ollama engine that comes along with commit `c2b7368d`. Do not reimplement that engine from this file. Section 8 is Ollama work that is absent from this tree.

**中文**

| 状态 | 含义 |
|---|---|
| 本仓库 | 已在 Susan 客户端实现（命令行、桌面应用、本地 daemon）。 |
| 客户端契约 | daemon 发给 `{SUSAN_CLOUD_HOST}` 的 HTTP。应答它的服务端不在本文规定。 |
| 本客户端没有 | 以后才做，或本代码树里仍沿用的 Ollama 名字。要做成今天的 Susan，就不要额外加上。 |

第 7 节是提交 `c2b7368d` 自带的 Ollama 引擎。不要凭本文件重写那个引擎。第 8 节是本代码树里没有的 Ollama 变更。

## 2. Version baseline / 版本基线

**English**

This tree last contains Ollama commit `c2b7368d` (8 October 2026, Ollama pull request #18879). Susan recorded that merge on 9 October 2026 (`275be9a2`, brought to `main` by pull request #17).

That commit is older than Ollama `v0.40.11` (24 October 2026). As of 2 December 2026, public Ollama stable is **v0.40.19** (26 November 2026). **v0.40.20-rc0** was built on 28 November 2026. This checkout has not pulled `v0.40.11` through `v0.40.19`. See section 8.

`origin` is `https://github.com/AlbertLi255/Susan.git`. No `upstream` remote is configured. The Go module path remains `github.com/ollama/ollama`. CMake cache variables remain `OLLAMA_*`. The Docker build context directory remains `/go/src/github.com/ollama/ollama`, and native libraries remain under `lib/ollama`. The image binary is `/bin/susan`.

**中文**

本代码树最后包含的 Ollama 提交是 `c2b7368d`（2026 年 10 月 8 日，Ollama pull request #18879）。Susan 在 2026 年 10 月 9 日记录了这次合并（`275be9a2`，经 pull request #17 进入 `main`）。

该提交早于 Ollama `v0.40.11`（2026 年 10 月 24 日）。截至 2026 年 12 月 2 日，Ollama 公开稳定版是 **v0.40.19**（2026 年 11 月 26 日）。**v0.40.20-rc0** 于 2026 年 11 月 28 日构建。本次检出尚未拉取 `v0.40.11` 至 `v0.40.19`。见第 8 节。

`origin` 是 `https://github.com/AlbertLi255/Susan.git`。没有配置 `upstream` 远程。Go module 路径仍是 `github.com/ollama/ollama`。CMake 缓存变量仍是 `OLLAMA_*`。Docker 构建目录仍是 `/go/src/github.com/ollama/ollama`，原生库仍在 `lib/ollama`。镜像里的可执行文件是 `/bin/susan`。

## 3. Identity, environment, and files / 品牌、环境变量与文件

Status: **in this repo**.

状态：**本仓库**。

### 3.1 Names that differ from Ollama / 与 Ollama 不同的名字

| Item / 项 | Susan, as implemented / Susan 的现有实现 |
|---|---|
| CLI binary / 命令行程序 | `susan`, `susan.exe` |
| Default listen address / 默认监听地址 | `127.0.0.1:14343`. Publishing the API is explicit: `SUSAN_HOST=0.0.0.0:14343`. / 默认 `127.0.0.1:14343`。对外发布要显式设置 `SUSAN_HOST=0.0.0.0:14343`。 |
| Docker image listen / Docker 镜像监听 | The image sets `SUSAN_HOST=0.0.0.0:14343`, exposes `14343`, entrypoint `/bin/susan`, command `serve`. / 镜像设置 `SUSAN_HOST=0.0.0.0:14343`，暴露 `14343`，入口 `/bin/susan`，命令 `serve`。 |
| HTTP User-Agent | `susan/<version> (<arch> <os>) Go/<go version>` |
| Root page / 根路径 | `GET /` and `HEAD /` return the text `Susan is running`. / `GET /` 和 `HEAD /` 返回文本 `Susan is running`。 |
| Windows tray title / Windows 托盘标题 | `Susan is running` |
| macOS app / macOS 应用 | Bundle `Susan.app`, installed at `/Applications/Susan.app`, update archive `Susan-darwin.zip`. / 包名 `Susan.app`，安装在 `/Applications/Susan.app`，更新包 `Susan-darwin.zip`。 |
| Windows installer files / Windows 安装文件 | Build artifact `windows-susan-app-<arch>.exe`. Updater file name `SusanSetup.exe`. / 构建产物 `windows-susan-app-<arch>.exe`。更新器文件名 `SusanSetup.exe`。 |
| Old `OLLAMA_HOST` | Ignored. Only `SUSAN_HOST` is read. / 忽略。只读 `SUSAN_HOST`。 |
| Cloud version header / 云端版本头 | Still `X-Ollama-Client-Version`. The value is the client version. This header name has not been renamed. / 仍是 `X-Ollama-Client-Version`。值是客户端版本。这个头名字还没有改。 |
| `server.json` field / `server.json` 字段 | The key is still `disable_ollama_cloud`. / 键名仍是 `disable_ollama_cloud`。 |
| Visible copy / 可见文案 | CLI, desktop, and docs are only partly switched to Susan. `README.md` still links to ollama.com installers and docs. Matching today means leaving those links. / 命令行、桌面和文档只完成了部分替换。`README.md` 仍链到 ollama.com。要和今天一致，就保留这些链接。 |

`ConnectableHost()` still rewrites an unspecified or wildcard bind address to `127.0.0.1` or `::1` before the client dials it.

`ConnectableHost()` 仍会在客户端拨号前，把未指定或通配的绑定地址改成 `127.0.0.1` 或 `::1`。

### 3.2 Runtime environment variables / 运行时环境变量

**English**

Every former `OLLAMA_*` runtime variable is `SUSAN_*` with the same meaning. CMake variables such as `OLLAMA_LLAMA_BACKENDS` stay `OLLAMA_*`. An empty or invalid `SUSAN_CLOUD_HOST` is described in section 4.1, because sign-in and ordinary cloud calls do not use the same fallback.

**中文**

原来的每个 `OLLAMA_*` 运行时变量都改成了同含义的 `SUSAN_*`。`OLLAMA_LLAMA_BACKENDS` 这类 CMake 变量保持 `OLLAMA_*`。空的或非法的 `SUSAN_CLOUD_HOST` 见第 4.1 节，因为登录和普通云请求的回退不一样。

| Variable / 变量 | Role / 作用 |
|---|---|
| `SUSAN_HOST` | Daemon listen and client URL. Default `127.0.0.1:14343`. / daemon 监听地址和客户端 URL。默认 `127.0.0.1:14343`。 |
| `SUSAN_MODELS` | Model directory. Default `$HOME/.susan/models`. / 模型目录。默认 `$HOME/.susan/models`。 |
| `SUSAN_ORIGINS` | Comma-separated allowed browser origins. / 逗号分隔的浏览器来源白名单。 |
| `SUSAN_KEEP_ALIVE` | How long a model stays loaded. Default `5m`. / 模型在内存中保留多久。默认 `5m`。 |
| `SUSAN_LOAD_TIMEOUT` | How long a load may stall. Default `5m`. / 加载允许停顿多久。默认 `5m`。 |
| `SUSAN_DEBUG` | Debug log level. / 调试日志级别。 |
| `SUSAN_DEBUG_LOG_REQUESTS` | Log inference bodies and write replay curls. / 记录推理请求体并写出可重放的 curl。 |
| `SUSAN_NO_CLOUD` | Turn off remote inference and web search. / 关闭远程推理和网页搜索。 |
| `SUSAN_CLOUD_HOST` | Account, device sign-in, and cloud metadata base URL. Default when unset: `https://ollama.com`. See section 4.1 for the sign-in exception. / 账号、设备登录和云端元数据的基址。未设置时默认 `https://ollama.com`。登录例外见第 4.1 节。 |
| `SUSAN_CLOUD_BASE_URL` | Development-only cloud proxy override. Release mode accepts a loopback URL only. Empty means use `SUSAN_CLOUD_HOST`. / 仅开发用的云代理覆盖。发布模式只接受回环地址。空值表示用 `SUSAN_CLOUD_HOST`。 |
| `SUSAN_REMOTES` | Allowed remote-model hosts. Default is the `SUSAN_CLOUD_HOST` hostname. / 允许的远程模型主机。默认是 `SUSAN_CLOUD_HOST` 的主机名。 |
| `SUSAN_API_KEY` | The renamed Ollama API-key variable. Qwen Code's launch config stores this name. The llama-server child process inherits it because `SetupLlamaServerCommandEnv` copies the daemon's whole environment (`os.Environ()`). The daemon does not read it to call the Susan platform. / 改名后的 Ollama API key 变量。Qwen Code 的启动配置写入这个名字。llama-server 子进程通过继承 daemon 的完整环境（`os.Environ()`）拿到它。daemon 不用它去调用 Susan 平台。 |
| `SUSAN_AUTH` | Enable the inherited local auth switch. / 打开继承下来的本地认证开关。 |
| `SUSAN_CONTEXT_LENGTH` | Default context length when the request does not set one. / 请求未指定时的默认上下文长度。 |
| `SUSAN_NUM_PARALLEL` | Parallel requests. Default `1`. / 并行请求数。默认 `1`。 |
| `SUSAN_MAX_LOADED_MODELS` | Maximum loaded models per GPU. Default `0` (automatic). / 每块 GPU 最多加载的模型数。默认 `0`（自动）。 |
| `SUSAN_MAX_QUEUE` | Maximum queued requests. Default `512`. / 最大排队请求数。默认 `512`。 |
| `SUSAN_MAX_TRANSFER_STREAMS` | Parallel streams for safetensors pull and push. Default `4`. / safetensors 拉取和推送的并行流。默认 `4`。 |
| `SUSAN_FLASH_ATTENTION` | Flash attention switch. / Flash attention 开关。 |
| `SUSAN_KV_CACHE_TYPE` | K/V cache quantization. Default `f16`. / K/V 缓存量化。默认 `f16`。 |
| `SUSAN_GPU_OVERHEAD` | Bytes of VRAM to reserve per GPU. / 每块 GPU 预留的显存字节数。 |
| `SUSAN_IGPU_ENABLE` | Enable integrated GPUs. / 启用集成 GPU。 |
| `SUSAN_VULKAN` | Enable Vulkan where the binary includes it. / 在包含 Vulkan 的二进制里启用它。 |
| `SUSAN_LLM_LIBRARY` | Force one LLM library and skip detection. / 指定 LLM 库，跳过自动检测。 |
| `SUSAN_SCHED_SPREAD` | Spread a model across all GPUs. / 把一个模型铺到所有 GPU。 |
| `SUSAN_GO_TEMPLATE` | Allow Modelfile `TEMPLATE` rendering. / 允许 Modelfile 的 `TEMPLATE` 渲染。 |
| `SUSAN_CREATE_REMOTE` | Force model creation through the server API even when the server is local. / 即使服务在本机，也强制通过服务端 API 创建模型。 |
| `SUSAN_EDITOR` | Editor for the interactive prompt (`Ctrl+G`). / 交互提示用的编辑器（`Ctrl+G`）。 |
| `SUSAN_NOHISTORY` | Do not keep readline history. / 不保留 readline 历史。 |
| `SUSAN_NOPRUNE` | Do not prune model blobs on startup. / 启动时不清理模型 blob。 |
| `SUSAN_EXPERIMENT` | Comma-separated experimental flags. The only recognized value today is `client2`, which is already deprecated: setting it only makes the daemon print one deprecation warning on start. The variable exists as a naming slot for future experiments. / 逗号分隔的实验性开关列表。当前唯一识别值是 `client2`，它已废弃——设置它只会让 daemon 启动时打印一条废弃警告。此变量存在是为未来实验性功能预留命名位置。 |

Test-only names, not product settings: `SUSAN_TEST_MODEL`, `SUSAN_TEST_EXISTING`, `SUSAN_TEST_LOG_SERVER`, `SUSAN_TEST_HOST_OS`, `SUSAN_TEST_HOST_ARCH`, `SUSAN_MAX_VRAM`, `SUSAN_LIBRARY_PATH`, `SUSAN_LAUNCH_DSH_API_KEY`. The last of those is a local placeholder written into the DeepSeek Harness launch config. It is not a platform credential.

仅测试使用、不是产品设置：`SUSAN_TEST_MODEL`、`SUSAN_TEST_EXISTING`、`SUSAN_TEST_LOG_SERVER`、`SUSAN_TEST_HOST_OS`、`SUSAN_TEST_HOST_ARCH`、`SUSAN_MAX_VRAM`、`SUSAN_LIBRARY_PATH`、`SUSAN_LAUNCH_DSH_API_KEY`。最后一个是写进 DeepSeek Harness 启动配置的本地占位符，不是平台凭据。

**About `SUSAN_API_KEY` propagation** / **关于 `SUSAN_API_KEY` 的传递**：This variable reaches the `llama-server` subprocess by environment inheritance: `SetupLlamaServerCommandEnv` in `llm/llama_server.go` sets `cmd.Env = os.Environ()`, so whatever the daemon was started with is passed through wholesale. There is no explicit `os.Setenv` for it anywhere. The daemon never reads it for its own platform calls. All account / device / signature requests from the daemon use either Bearer tokens (§4.4) or Ed25519 device signatures (§5.1). This is why §9 lists "daemon calls the platform with Bearer `sk-susan-...`" as a common mistake to avoid.

**关于 `SUSAN_API_KEY` 的传递**：这个变量是靠环境继承到达 `llama-server` 子进程的：`llm/llama_server.go` 的 `SetupLlamaServerCommandEnv` 执行 `cmd.Env = os.Environ()`，daemon 启动时的整个环境原样传给子进程。代码里没有任何地方显式 `os.Setenv` 它。daemon 本身从不读取它。daemon 调用 Susan 平台的所有账号/设备/签名请求要么用 Bearer 令牌（§4.4），要么用 Ed25519 设备签名（§5.1）。这也是 §9 把"daemon 用 `Bearer sk-susan-...` 调平台"列为常见误加项的原因。

There is no `SUSAN_REGISTRY_HOST`. Pull and push use `registry.ollama.ai` (`manifest` default public host). `SUSAN_CLOUD_HOST` does not change that host.

没有 `SUSAN_REGISTRY_HOST`。pull 和 push 使用 `registry.ollama.ai`（`manifest` 的默认公共主机）。`SUSAN_CLOUD_HOST` 不改变这个主机。

### 3.3 Files on disk / 磁盘上的文件

A new install does not migrate an existing Ollama directory.

新安装不迁移已有的 Ollama 目录。

| Path / 路径 | Contents / 内容 |
|---|---|
| `$HOME/.susan/models` | Model store. / 模型库。 |
| `$HOME/.susan/id_ed25519` | OpenSSH Ed25519 private key. Created on `susan serve` when missing, mode `0600`. The CLI prints `Couldn't find '~/.susan/id_ed25519'. Generating new private key.` before writing it — this is not silent. / OpenSSH Ed25519 私钥。`susan serve` 发现缺失时生成，权限 `0600`。生成前 CLI 会打印一行 `Couldn't find '~/.susan/id_ed25519'. Generating new private key.` — 不是静默操作。 |
| `$HOME/.susan/id_ed25519.pub` | OpenSSH authorized-key line `ssh-ed25519 ...`. Sent as `public_key`. / OpenSSH 公钥行 `ssh-ed25519 ...`。作为 `public_key` 发送。 |
| `$HOME/.susan/auth.json` | Platform session. Fields: `version` (always `1`), `cloud_host`, `token_type`, `access_token`, `refresh_token`, `expires_at`, `device_name`. A file whose `cloud_host` is not the current cloud host is ignored. On POSIX, permissions wider than `0600` are tightened. On Windows, `auth/credentials_windows.go` applies a per-user ACL (current user only) via `secur32` syscall; the POSIX `credentials_other.go` is compiled out. / 平台会话。字段：`version`（固定 `1`）、`cloud_host`、`token_type`、`access_token`、`refresh_token`、`expires_at`、`device_name`。`cloud_host` 与当前云主机不一致时忽略。POSIX 上宽于 `0600` 的权限会被收紧。Windows 上走 `auth/credentials_windows.go`，通过 `secur32` 系统调用写入仅限当前用户的 ACL；POSIX 版 `credentials_other.go` 在 Windows 上不编译。 |
| `$HOME/.susan/server.json` | Optional. Field `disable_ollama_cloud`. / 可选。字段 `disable_ollama_cloud`。 |
| `$HOME/.susan/cache/model-recommendations.json` | Recommendation snapshot when `SUSAN_CLOUD_HOST` is unset. / 未设置 `SUSAN_CLOUD_HOST` 时的推荐快照。 |
| `$HOME/.susan/cache/model-recommendations-<host>.json` | Snapshot when `SUSAN_CLOUD_HOST` is set. `:` becomes `_`, and `[` `]` are removed. Example: `127.0.0.1:8000` becomes `model-recommendations-127.0.0.1_8000.json`. / 设置了 `SUSAN_CLOUD_HOST` 时的快照。`:` 换成 `_`，去掉 `[` 和 `]`。例如 `127.0.0.1:8000` 变成 `model-recommendations-127.0.0.1_8000.json`。 |
| `$HOME/.susan/config.json` | Linux desktop legacy config. / Linux 桌面的旧配置。 |
| `$HOME/.susan/db.sqlite` | Linux desktop database. / Linux 桌面数据库。 |
| `$HOME/.susan/logs/server.log` | macOS server log. / macOS 服务日志。 |
| `$HOME/Library/Application Support/Susan/susan.pid` | macOS server pid. / macOS 服务 pid。 |
| `$HOME/Library/Application Support/Susan/db.sqlite` | macOS desktop database. / macOS 桌面数据库。 |
| `$HOME/Library/Application Support/Susan/config.json` | macOS legacy config. / macOS 旧配置。 |
| `%LOCALAPPDATA%\Susan\susan.pid` | Windows server pid. / Windows 服务 pid。 |
| `%LOCALAPPDATA%\Susan\server.log` | Windows server log. / Windows 服务日志。 |
| `%LOCALAPPDATA%\Susan\db.sqlite` | Windows desktop database. / Windows 桌面数据库。 |
| `%LOCALAPPDATA%\Susan\config.json` | Windows legacy config. / Windows 旧配置。 |
| `%LOCALAPPDATA%\Susan\updates_v2` | Windows update staging. Old `%LOCALAPPDATA%\Susan\updates` is only cleaned up. / Windows 更新暂存目录。旧的 `%LOCALAPPDATA%\Susan\updates` 只做清理。 |
| `%LOCALAPPDATA%\Susan\upgrade.log`, `upgraded`, `SusanSetup.exe` | Windows updater log, marker, and downloaded installer. / Windows 更新日志、标记和下载的安装包。 |

### 3.4 Model source suffix resolution (`internal/modelref/`, `server/model_resolver.go`) / 模型来源后缀解析

Status: **in this repo**.

状态：**本仓库**。

Susan 扩展了 Ollama 的模型名字，允许用户显式指定模型来源：`<model>:cloud` 或 `<model>:local`。这个解析逻辑完全是 Susan 加的，commit `c2b7368d` 里没有。

| Path / 路径 | Role / 作用 |
|---|---|
| `internal/modelref/modelref.go` | 后缀解析核心。`ParseRef` 把 `foo:cloud` / `foo:local` / `foo:8b-cloud` 拆成 `Base` + `Source`。`NormalizePullName` 把 `:cloud` 拉取名转换成 Ollama registry 认得的 `<tag>-cloud` 后缀或 `:cloud` 后缀。`toLegacyCloudPullName` 处理"有显式 tag 时走 `:cloud`、没显式 tag 时走 `-cloud`"的规则。 |
| `server/model_resolver.go` | server 层的封装。`parseAndValidateModelRef`、`parseNormalizePullModelRef`、`parseDeleteModelRef` 把 `modelref.ParseRef` 的结果和 Ollama 原生 `model.Name` 解析合并。所有 `/api/*` 路由的 `model` 参数都先经它解析。 |

行为要点：
- `foo:cloud` → `Base="foo"`, `Source=ModelSourceCloud`
- `foo:local` → `Base="foo"`, `Source=ModelSourceLocal`
- `foo:8b-cloud`（tag 后面加 `-cloud`）→ 同样识别为 `ModelSourceCloud`，Base 变为 `foo:8b`
- `foo:cloud:local` → 冲突，返回 `ErrConflictingSourceSuffix`
- digest 引用（`sha256-xxx`）不接受 `:cloud`
- pull 时，`foo:cloud` 归一化成 `registry.ollama.ai/library/foo:cloud`（或 `foo:8b-cloud`）

### 3.5 Internal proxy layer (`internal/proxy/`, `server/codex_proxy.go`) / Codex / Claude Desktop 反向代理

Status: **in this repo**.

状态：**本仓库**。

Susan 为 Codex Desktop 和 Claude Desktop 提供了 loopback-only 的反向代理入口。上游 Ollama 没有这套。

| Route / 路由 | Role / 作用 |
|---|---|
| `POST /api/codex/*path` | Codex Desktop 把 Ollama `base_url` 指向这里。代理内部按请求路由到 Ollama 原生模型、OpenAI Codex Native 模型、或云端签名的 Susan 模型。 |
| `internal/proxy/codex_desktop.go` | Codex Desktop 代理核心。区分原生 vs Ollama 路由、处理 `ollama-local-codex` sentinel API key、管理 per-request upstream 选择。 |
| `internal/proxy/claude_desktop*.go` | Claude Desktop 代理核心，模型 catalog / access 控制。 |

这些代理与 §5.1 的 `cloud_proxy.go` 是两条独立的路径：Codex / Claude Desktop 自己的 API key 走它们的上游；云端模型走设备签名（§5.1）。两种签名互不干扰。

### 3.6 `susan://` URL scheme registration / Windows URL scheme 注册

Status: **in this repo**.

状态：**本仓库**。

Windows 安装器和桌面 app 会在 HKCU 注册 `susan://` 协议，让浏览器能把授权页 deep-link 回 Susan Desktop。同时兼容遗留的 `ollama://`。

| Item / 项 | Detail / 细节 |
|---|---|
| `app/cmd/app/app_windows.go` `registerSusanURLScheme` | 写入 HKCU 下的 `susan://` 命令注册表。 |
| `app/ollama.iss` | Inno Setup 里声明 `susan://` protocol。 |
| `app/cmd/app/app.go` `parseURLScheme` | 启动参数里 `susan://apps` → 打开 Apps 面板；`susan://connect` → 打开连接面板；`susan://` 裸协议 → 打开主窗口。`ollama://` 同一套处理。 |

## 4. Sign-in and the platform client contract / 登录与平台客户端契约

Status: the local API and the HTTP caller are **in this repo**. The paths below are the **client contract**.

状态：本地 API 和发起 HTTP 的代码在**本仓库**。下面的路径是**客户端契约**。

### 4.1 Who calls whom / 谁调用谁

**English**

CLI and Desktop call only `127.0.0.1:14343`. Only the daemon calls `{cloud}`.

`CloudHost()` rules:

- Unset: `https://ollama.com`.
- Accepted: `https://api.susan.com`, or loopback `http://127.0.0.1:8000`, `http://localhost:8000`, `http://[::1]:8000`.
- Rejected, then the default `https://ollama.com` is used: non-loopback `http://`, any path, query, fragment, or userinfo, a missing scheme, or a scheme other than `http`/`https`. A warning is logged.
- `CloudHostConfigured()` is true only when `SUSAN_CLOUD_HOST` is set and not blank. An invalid value is still "configured" for this check; `CloudHost()` itself falls back.

Sign-in does not use that fallback:

- `POST /api/signin/device` with `CloudHostConfigured() == false` returns HTTP 400 and `{"error":"Susan cloud is not configured; set the SUSAN_CLOUD_HOST environment variable to your Susan platform (for example http://localhost:8000) and restart the daemon"}`. It does not call ollama.com.
- A cloud inference 401 can still start a device flow. That path calls `CloudHost()`, so an unset variable does target `https://ollama.com`.

**中文**

命令行和桌面端只访问 `127.0.0.1:14343`。只有 daemon 访问 `{cloud}`。

`CloudHost()` 的规则：

- 未设置：`https://ollama.com`。
- 接受：`https://api.susan.com`，或回环的 `http://127.0.0.1:8000`、`http://localhost:8000`、`http://[::1]:8000`。
- 拒绝后使用默认 `https://ollama.com`：非回环的 `http://`，任何路径、查询、片段或 userinfo，缺少协议，或不是 `http`/`https`。会记一条警告。
- 只有 `SUSAN_CLOUD_HOST` 已设置且不是空白时，`CloudHostConfigured()` 才为真。非法值对这个判断仍算“已配置”；真正回退的是 `CloudHost()`。

登录不使用这个回退：

- `CloudHostConfigured() == false` 时，`POST /api/signin/device` 返回 HTTP 400，正文是 `{"error":"Susan cloud is not configured; set the SUSAN_CLOUD_HOST environment variable to your Susan platform (for example http://localhost:8000) and restart the daemon"}`。它不会去连 ollama.com。
- 云端推理的 401 仍可能发起设备登录。那条路径调用 `CloudHost()`，所以变量未设置时目标是 `https://ollama.com`。

### 4.2 Local API / 本地 API

| Call / 调用 | Body and result / 正文与结果 |
|---|---|
| `POST /api/signin/device` | JSON `{"client_name":"...","force":false}`. CLI sends `client_name` `Susan CLI`. Desktop sends `Susan Desktop`. `force` true abandons a live pending flow. Success JSON is the status object in 4.3. It never contains `device_code`, `access_token`, or `refresh_token`. Platform unreachable: HTTP 502 `could not reach Susan platform: ...`. / JSON `{"client_name":"...","force":false}`。命令行的 `client_name` 是 `Susan CLI`。桌面是 `Susan Desktop`。`force` 为真时放弃进行中的流程。成功 JSON 是第 4.3 节的状态对象。绝不包含 `device_code`、`access_token`、`refresh_token`。平台不可达：HTTP 502，`could not reach Susan platform: ...`。 |
| `GET /api/signin/device` | Same status object. / 同一个状态对象。 |
| `POST /api/me` | See 4.5. / 见第 4.5 节。 |
| `POST /api/signout` | Optional JSON `{"revoke":true}`. See 4.6. / 可选 JSON `{"revoke":true}`。见第 4.6 节。 |

One daemon has one device flow. A pending, unexpired flow is reused by CLI, Desktop, and the 401 helper, unless `force` is true. Approving it signs in every client of that daemon.

一个 daemon 只有一个设备登录流程。未过期的 pending 流程会被命令行、桌面和 401 辅助逻辑复用，除非 `force` 为真。用户批准后，这个 daemon 上的所有客户端都变为已登录。

### 4.2.1 Additional local API endpoints / 其他本地 API 端点

These are extra local endpoints Susan adds on top of the upstream `/api/*` routes. They are all in `server/routes.go` and all proxy or read state for the desktop UI.

这些是 Susan 在 Ollama 上游 `/api/*` 路由之上新增的本地端点。都在 `server/routes.go` 里注册，用于桌面 UI 的代理或状态读取。

| Call / 调用 | Behavior / 行为 |
|---|---|
| `GET /api/status` | Returns `{"cloud":{"disabled":<bool>,"source":"<none|env|config|both>"}}` from `internalcloud.Status()`, which reports `envconfig.NoCloud()` and `envconfig.NoCloudSource()`. `source` is `"env"` when only `SUSAN_NO_CLOUD` disables cloud, `"config"` when only `~/.susan/server.json` `disable_ollama_cloud` does, `"both"` when both do, and `"none"` when cloud is enabled. Useful for desktop UI to show a cloud-disabled banner. / 返回 `{"cloud":{"disabled":<bool>,"source":"<none|env|config|both>"}}`，来自 `internalcloud.Status()`（即 `envconfig.NoCloud()` 和 `envconfig.NoCloudSource()`）。只有 `SUSAN_NO_CLOUD` 时 `source` 是 `"env"`，只有 `server.json` 的 `disable_ollama_cloud` 时是 `"config"`，两者都有是 `"both"`，云端可用是 `"none"`。桌面 UI 用它判断是否显示"云端已禁用"横幅。 |
| `GET /api/balance` | Proxies (with device signature, §5.1) to `CloudHost()/api/balance` — the upstream path is the same as the local path, not `/api/user/balance`. It deletes any incoming `Authorization` header first, then re-signs. Returns the Susan platform balance object. Upstream Ollama has no such route. / 用设备签名代理到 `CloudHost()/api/balance`——上游路径与本地路径相同，不是 `/api/user/balance`。先删除入站 `Authorization` 头再重新签名。返回 Susan 平台余额对象。上游 Ollama 没有这个路由。 |
| `GET /api/usage` | Same proxy pattern as `/api/balance`, forwarded to `CloudHost()/api/usage` (query string preserved). Returns the Susan platform usage object (tokens used this cycle, etc.). / 与 `/api/balance` 同模式代理到 `CloudHost()/api/usage`（保留查询串）。返回 Susan 平台用量对象（本周期 token 用量等）。 |
| `POST /api/experimental/web_search` | Proxies to `CloudHost()/api/web_search`. Before the proxy it strips any incoming `Authorization` header (so local clients can't inject their own cloud credentials), then re-signs with device signature. Handled by `webExperimentalProxyHandler` in `server/routes.go`. / 代理到 `CloudHost()/api/web_search`。代理前先去掉任何入站 `Authorization` 头（防止本地客户端注入自己的云凭据），再用设备签名重新签名。由 `server/routes.go` 的 `webExperimentalProxyHandler` 处理。 |
| `POST /api/experimental/web_fetch` | Same proxy pattern as `web_search` above, forwarded to `CloudHost()/api/web_fetch`. / 和 `web_search` 同模式代理到 `CloudHost()/api/web_fetch`。 |

All five routes are local-only. They do not exist upstream Ollama.

这五个路由都是 Susan 新增的，上游 Ollama 没有。

### 4.3 Status object / 状态对象

```json
{
  "state": "pending",
  "user_code": "K7PX-3MQD",
  "verification_uri": "http://localhost:3000/device",
  "verification_uri_complete": "http://localhost:3000/device?user_code=K7PX-3MQD",
  "expires_in": 900,
  "error": ""
}
```

`state` is one of `idle`, `pending`, `authorized`, `denied`, `expired`, `failed`.

`state` 是 `idle`、`pending`、`authorized`、`denied`、`expired`、`failed` 之一。

The daemon polls the platform. Local clients poll the daemon. The CLI polls every 2 seconds. That local poll does not change the platform interval.

daemon 轮询平台。本地客户端轮询 daemon。命令行每 2 秒轮询一次。这次本地轮询不改变平台的间隔。

### 4.4 What the daemon sends to the platform / daemon 发给平台的内容

Device name is the machine hostname, or `unknown-device` if the hostname cannot be read. The public key is the full `ssh-ed25519 ...` line.

设备名是机器主机名；读不到主机名时用 `unknown-device`。公钥是完整的 `ssh-ed25519 ...` 一行。

| Daemon call / daemon 调用 | Request / 请求 | Response the client stores or branches on / 客户端保存或用来分支的响应 |
|---|---|---|
| `POST {cloud}/auth/device` | JSON `public_key`, `device_name`, `client_name`. / JSON 含 `public_key`、`device_name`、`client_name`。 | `device_code`, `user_code`, `verification_uri`, `verification_uri_complete`, `expires_in`, `interval`. `device_code` stays in daemon memory. Missing `interval` is treated as 5 seconds. Missing `expires_in` is treated as 900 seconds. HTTP 422 means the platform rejected the public key. / `device_code`、`user_code`、`verification_uri`、`verification_uri_complete`、`expires_in`、`interval`。`device_code` 只留在 daemon 内存。缺少 `interval` 按 5 秒。缺少 `expires_in` 按 900 秒。HTTP 422 表示平台拒绝了公钥。 |
| `POST {cloud}/auth/token` | `grant_type` `urn:ietf:params:oauth:grant-type:device_code` and `device_code`. Refresh uses `grant_type` `refresh_token` and `refresh_token`. / 设备码授权带 `grant_type` `urn:ietf:params:oauth:grant-type:device_code` 和 `device_code`。刷新使用 `grant_type` `refresh_token` 和 `refresh_token`。 | `access_token`, `token_type`, `refresh_token`, `expires_in`. HTTP 400 body `{"error":"...","error_description":"...","interval":5}`. / `access_token`、`token_type`、`refresh_token`、`expires_in`。HTTP 400 正文 `{"error":"...","error_description":"...","interval":5}`。 |
| Token poll errors / 令牌轮询错误 | The daemon handles these `error` codes. / daemon 处理这些 `error` 码。 | `authorization_pending`: keep polling; adopt `interval` when present. `slow_down`: use the returned `interval`, or add 5 seconds. After every attempt, sleep `interval + 1s`. `access_denied` → state `denied`. `expired_token` → state `expired`. `invalid_grant`, `invalid_request`, `unsupported_grant_type`, and any other code → state `failed`. Network errors and HTTP 5xx retry until `expires_in` elapses. / `authorization_pending`：继续轮询；有 `interval` 就采用。`slow_down`：用返回的 `interval`，否则加 5 秒。每次尝试后睡眠 `interval + 1s`。`access_denied` → 状态 `denied`。`expired_token` → 状态 `expired`。`invalid_grant`、`invalid_request`、`unsupported_grant_type` 以及其他码 → 状态 `failed`。网络错误和 HTTP 5xx 会重试，直到 `expires_in` 用完。 |
| `GET {cloud}/api/user/profile` | `Authorization: Bearer <access_token>`. Refresh first when the access token has under 60 seconds left. / `Authorization: Bearer <access_token>`。访问令牌剩余不足 60 秒时先刷新。 | `id`, `email`, `username`, `created_at`. `id` must be a UUID. / `id`、`email`、`username`、`created_at`。`id` 必须是 UUID。 |
| `GET {cloud}/api/billing/overview` | Bearer, same session. / 同一个会话的 Bearer。 | JSON `{"plan":"pro"}`. Any non-2xx becomes an empty plan. It is not turned into `free`. / JSON `{"plan":"pro"}`。任何非 2xx 都变成空套餐。不会改成 `free`。 |
| `GET {cloud}/api/user/devices` | Bearer. Used by revoke. / Bearer。注销设备时使用。 | Array of `{id,user_id,device_name,public_key,last_active,created_at}`. / `{id,user_id,device_name,public_key,last_active,created_at}` 的数组。 |
| `DELETE {cloud}/api/user/devices/{id}` | Bearer. The id is the device whose `public_key` equals this machine's public key. / Bearer。id 是 `public_key` 等于本机公钥的那台设备。 | HTTP 2xx. / HTTP 2xx。 |

Account calls use Bearer tokens. Cloud inference signing is separate and is in section 5.1. The daemon does not send `SUSAN_API_KEY` on these calls.

账号调用使用 Bearer 令牌。云端推理签名是另一套，见第 5.1 节。这些调用不发送 `SUSAN_API_KEY`。

### 4.5 `POST /api/me` / `POST /api/me`

| Condition / 条件 | Local response / 本地响应 |
|---|---|
| No `auth.json`, or `cloud_host` does not match | HTTP 401 `{"error":"unauthorized","signin_url":"<verification_uri_complete>"}`. `signin_url` is omitted when the device flow cannot be started. / HTTP 401 `{"error":"unauthorized","signin_url":"<verification_uri_complete>"}`。设备流程启动失败时不带 `signin_url`。 |
| Profile or token store fails | HTTP 503 `{"error":"account unavailable"}`. / HTTP 503 `{"error":"account unavailable"}`。 |
| Profile HTTP 401 | HTTP 401, same shape as signed-out. / HTTP 401，形状与未登录相同。 |
| Profile HTTP 5xx or other non-2xx | HTTP 503 `account unavailable`. / HTTP 503 `account unavailable`。 |
| Success | HTTP 200 `{"id":"<uuid>","email":"...","name":"<username>","plan":"<plan or empty>"}`. An expired Pro plan is whatever string the overview returns; this client does not rewrite it. A failed overview leaves `plan` as `""`. / HTTP 200 `{"id":"<uuid>","email":"...","name":"<username>","plan":"<套餐或空字符串>"}`。过期 Pro 是 overview 返回的原字符串，客户端不改写。overview 失败时 `plan` 为 `""`。 |

Client name on that 401 link:

这次 401 链接上的客户端名字：

| Request / 请求 | `client_name` sent to `POST /auth/device` |
|---|---|
| Header `X-Susan-Client: desktop` (any case) / 请求头 `X-Susan-Client: desktop`（不区分大小写） | `Susan Desktop` |
| User-Agent starts with `susan/` | `Susan CLI` |
| Anything else, including a nil request / 其他情况，包括空请求 | `Susan` |

Desktop injects `X-Susan-Client: desktop` on every request it sends to the daemon, both through the reverse proxy and through `api.Client`. The CLI User-Agent is the `susan/...` string in section 3.1. The header name is defined as constant `api.ClientKindHeader` in `api/client.go`.

桌面端发给 daemon 的每个请求都带 `X-Susan-Client: desktop`，反向代理和 `api.Client` 两条路都是。命令行的 User-Agent 是第 3.1 节的 `susan/...` 字符串。此头名在 `api/client.go` 里定义为常量 `api.ClientKindHeader`。

Empty `plan` is unknown. `PlanSatisfies` returns true for a required plan of `""` or `free`. Any other required plan needs a current plan that is non-empty and not `free`. An empty current plan therefore does not show "upgrade required".

空 `plan` 表示未知。要求的套餐是 `""` 或 `free` 时，`PlanSatisfies` 返回真。其他要求需要当前套餐非空且不是 `free`。所以当前套餐为空时不显示“需要升级”。

### 4.6 Sign-out / 登出

`POST /api/signout` with no body deletes `auth.json` and resets the in-memory flow so a poller cannot write credentials again. Response: `{"status":"signed out"}`.

`POST /api/signout` 不带正文时删除 `auth.json`，并重置内存中的流程，避免轮询器再次写回凭据。响应：`{"status":"signed out"}`。

`{"revoke":true}` first lists devices and `DELETE`s the one with this public key. Revoke failure is HTTP 502 `could not revoke device: ...` and local credentials stay. Missing credentials are HTTP 401 `you are not currently signed in`.

`{"revoke":true}` 会先列出设备，再 `DELETE` 公钥匹配的那一台。注销失败是 HTTP 502 `could not revoke device: ...`，本地凭据保留。没有凭据是 HTTP 401 `you are not currently signed in`。

### 4.7 CLI commands / 命令行

| Command / 命令 | Behavior / 行为 |
|---|---|
| `susan login` (`signin`) | If already signed in and `--force` is absent, print `Already signed in: <name> (<email>)` and return. Otherwise start the local device flow, open `verification_uri_complete` in a browser, and print `Please complete authorization in your browser:`, the URL, `Verification code: <user_code> (valid for 15 minutes)`, and `Waiting for authorization... (Ctrl+C to cancel)`. The "15 minutes" text is fixed; it does not read `expires_in`. / 已登录且没有 `--force` 时，打印 `Already signed in: <name> (<email>)` 并返回。否则启动本地设备流程，用浏览器打开 `verification_uri_complete`，并打印 `Please complete authorization in your browser:`、URL、`Verification code: <user_code> (valid for 15 minutes)` 和 `Waiting for authorization... (Ctrl+C to cancel)`。“15 minutes” 是固定文字，不读取 `expires_in`。 |
| `--force` | Start a new flow even if already signed in. / 即使已登录也开始新流程。 |
| Authorized / 已授权 | `Signed in successfully: <name> (<email>)`. / `Signed in successfully: <name> (<email>)`。 |
| Denied / 拒绝 | `authorization was denied`. |
| Expired / 过期 | `the verification code has expired; please run `susan login` again. If this device was previously signed in to another account, remove it from that account's devices page first` |
| `susan logout` (`signout`) | `Signed out. Local credentials have been deleted.` Then, without `--revoke`: `To also disable this device on the Susan platform, remove it from your account's devices page.` / `Signed out. Local credentials have been deleted.` 没有 `--revoke` 时再打印 `To also disable this device on the Susan platform, remove it from your account's devices page.` |
| `--revoke` | Sends `{"revoke":true}`. The extra devices-page sentence is omitted. / 发送 `{"revoke":true}`。不再打印设备页那一句。 |
| Passive 401 during `run` / `run` 时遇到的 401 | `Open this link to sign in, then run the command again:` plus the URL. If the URL query has `user_code`, also print `Verification code: <code>`. The command does not wait. / 打印 `Open this link to sign in, then run the command again:` 和 URL。URL 查询里有 `user_code` 时再打印 `Verification code: <code>`。命令不等待。 |

If an upstream cloud 401 body already contains `signin_url`, the daemon forwards that body unchanged. The Susan platform's 401 has no `signin_url`, so the daemon starts the device flow and adds one.

上游云端 401 正文里已经有 `signin_url` 时，daemon 原样转发。Susan 平台的 401 没有 `signin_url`，所以 daemon 启动设备流程并补上。

## 5. Cloud client behavior / 云端客户端行为

Status: **in this repo**, using the contract in 4.4 and 5.1.

状态：**本仓库**，使用第 4.4 节和第 5.1 节的契约。

### 5.1 Device signature on cloud inference / 云端推理的设备签名

**English**

`:cloud` requests from the local daemon are proxied to `CloudHost()` (or `SUSAN_CLOUD_BASE_URL` when that development override is valid). The daemon signs a request whose host equals the signing host:

1. Add query `ts` = current Unix seconds. A malformed original query is left intact and `ts` is prepended.
2. Challenge string is `<METHOD>,<request URI including the query>`.
3. Sign with `~/.susan/id_ed25519`.
4. Set `Authorization` to `<base64 public key without the ssh-ed25519 prefix>:<base64 signature blob>`.

This `Authorization` value is the device signature, not a Bearer token. Bearer is only used for the account calls in section 4.4. The proxy also sets `X-Ollama-Client-Version` to the client version.

`susan run <model>:cloud` goes through `/api/show` before `/api/chat` or `/api/generate`.

**中文**

本地 daemon 上的 `:cloud` 请求被代理到 `CloudHost()`（开发覆盖 `SUSAN_CLOUD_BASE_URL` 有效时用覆盖值）。主机名等于签名主机时，daemon 这样签名：

1. 加上查询参数 `ts`，值为当前 Unix 秒。原来的查询如果无法解析，就保持原样并把 `ts` 放在前面。
2. 待签名字符串是 `<方法>,<含查询的请求 URI>`。
3. 用 `~/.susan/id_ed25519` 签名。
4. `Authorization` 设为 `<去掉 ssh-ed25519 前缀的 base64 公钥>:<base64 签名>`。

这个 `Authorization` 是设备签名，不是 Bearer 令牌。Bearer 只用于第 4.4 节的账号调用。代理同时把 `X-Ollama-Client-Version` 设为客户端版本。

`susan run <model>:cloud` 在 `/api/chat` 或 `/api/generate` 之前先走 `/api/show`。

### 5.2 Upgrade prompts / 升级提示

`UsageLimitHit` is the only classifier. Desktop and CLI both call it.

`UsageLimitHit` 是唯一的分类器。桌面和命令行都调用它。

| Condition / 条件 | Class / 类别 | What the user sees / 用户看到的 |
|---|---|---|
| HTTP 402, or the error text contains `402` | `payment_required` | Desktop: existing upgrade bar. CLI: the platform message, then a blank line, `You've reached your usage limit, please upgrade to continue:`, then the URL. Pro (`PlanSatisfies` true) uses `https://susan.com/settings/billing`. Every other plan, including empty, uses `https://susan.com/upgrade`. / 桌面：现有升级条。命令行：平台原文，空行，`You've reached your usage limit, please upgrade to continue:`，然后是 URL。Pro（`PlanSatisfies` 为真）用 `https://susan.com/settings/billing`。其他套餐包括空套餐用 `https://susan.com/upgrade`。 |
| HTTP 403 or the text contains `403`, and the text contains `susancloud`, and the text does not contain `is reserved` | `susancloud_forbidden` | Same upgrade UI. The URL is always `https://susan.com/upgrade`. / 同一套升级界面。URL 固定是 `https://susan.com/upgrade`。 |
| HTTP 429, a reserved-namespace push 403 (`namespace "..." is reserved`), cloud disabled, or any other error / HTTP 429、保留命名空间 push 的 403（`namespace "..." is reserved`）、云端关闭，或其他错误 | none | Platform or local message only. No upgrade link. / 只显示平台或本地原文。没有升级链接。 |

A string error such as `402 Payment Required` counts, even when it is not a typed HTTP status.

`402 Payment Required` 这种字符串错误也算，即使它不是带类型的 HTTP 状态。

### 5.3 Recommendations, tags, and cloud stubs / 推荐、标签与云端占位清单

| Behavior / 行为 | Detail / 细节 |
|---|---|
| Recommendation URL / 推荐地址 | `GET {CloudHost}/api/experimental/model-recommendations`, device-signed, timeout 3 seconds, refresh every 4 hours with 0.8–1.2 jitter. Failures back off through 5 minutes, 15 minutes, 1 hour, 4 hours. / `GET {CloudHost}/api/experimental/model-recommendations`，设备签名，超时 3 秒，每 4 小时刷新，抖动 0.8–1.2 倍。失败后退避依次为 5 分钟、15 分钟、1 小时、4 小时。 |
| HTTP 404 | Treated as "this host does not provide recommendations". Debug log only. The current list is kept. Failure count is not increased. / 视为“该主机不提供推荐”。只记调试日志。保留当前列表。不增加失败次数。 |
| Unset `SUSAN_CLOUD_HOST` / 未设置 `SUSAN_CLOUD_HOST` | Built-in list is the upstream default, including its cloud entries, and the request still goes to `https://ollama.com`. / 内置列表是上游默认列表，包含其中的云端项，请求仍发往 `https://ollama.com`。 |
| Set `SUSAN_CLOUD_HOST` / 已设置 `SUSAN_CLOUD_HOST` | Built-in fallback drops names ending in `:cloud` or `-cloud`. A returned cloud item without `context_length` and `max_output_tokens` is dropped. Snapshot file is per host, section 3.3. / 内置兜底去掉以 `:cloud` 或 `-cloud` 结尾的名字。返回的云端项若没有 `context_length` 和 `max_output_tokens` 会被丢掉。快照文件按主机分开，见第 3.3 节。 |
| Cloud `/api/tags` during show-cache warmup / 模型信息缓存预热时的云端 `/api/tags` | HTTP 404 is a debug log: the host does not list models. Other failures warn. / HTTP 404 记调试日志：该主机不列出模型。其他失败记警告。 |
| Missing `:cloud` registry stub / 缺少 `:cloud` 仓库占位清单 | CLI pulls a stub only when the model is not already listed. An error containing `file does not exist` is a debug log. Any other pull error warns. / 命令行只在模型尚未列出时拉取占位清单。错误文本包含 `file does not exist` 时记调试日志。其他拉取错误记警告。 |

The desktop picker lists Susan cloud models only after the platform answers the recommendations and tags calls above. The client code for that is already in this repo.

桌面选择器要等平台应答上面的推荐和标签调用，才会列出 Susan 的云端模型。对应的客户端代码已经在本仓库。

### 5.4 Reserved namespaces / 保留命名空间

**English**

`POST` push returns HTTP 403 `namespace "<name>" is reserved` when the namespace matches. Matching is case-insensitive after trim. An empty namespace is not reserved.

Exact names:

`library`, `models`, `search`, `featured`, `latest`, `trending`, `cloud`, `local`, `hf`, `api`, `admin`, `account`, `docs`, `blog`, `signin`, `signup`, `device`, `download`, `system`, `susan`, `official`, `susanofficial`, `pricing`, `settings`, `support`, `connect`, `susancloud`, `chat`.

Any other name that starts with `susan` or `official` is also reserved (`susanfoo`, `officialbar`). This 403 contains `is reserved`, so section 5.2 does not add an upgrade link.

**中文**

push 的 `POST` 在命名空间命中时返回 HTTP 403 `namespace "<name>" is reserved`。比较前会去掉空白并忽略大小写。空命名空间不算保留。

精确名字：

`library`、`models`、`search`、`featured`、`latest`、`trending`、`cloud`、`local`、`hf`、`api`、`admin`、`account`、`docs`、`blog`、`signin`、`signup`、`device`、`download`、`system`、`susan`、`official`、`susanofficial`、`pricing`、`settings`、`support`、`connect`、`susancloud`、`chat`。

其他以 `susan` 或 `official` 开头的名字也保留（`susanfoo`、`officialbar`）。这个 403 含有 `is reserved`，所以第 5.2 节不追加升级链接。

### 5.5 CLI pull failure — cloud suggestion (`cmd/cloud_suggest.go`) / pull 失败时的云端模型推荐

Status: **in this repo**.

状态：**本仓库**。

When a pull fails because the model's default tag does not exist in the registry — detected by the error string `pull model manifest: file does not exist` — `pullWithCloudSuggestion` in `cmd/cloud_suggest.go` checks whether a `:cloud` variant exists by calling `client.Show` on `<name>:cloud` (the show response is proxied to ollama.com, so it answers "does a cloud version exist?"). Any show error means no suggestion. It only applies to default-tag names on the default registry (no explicit `:tag`, no `--insecure`, no existing `:cloud`/`:local` suffix, not a digest).

- Interactive TTY: prints `Did you mean "<name>:cloud"?` and asks for confirmation via `ConfirmPromptWithOptions`; on accept it pulls the `:cloud` name.
- Non-interactive (CI, script): returns the pull error augmented with `"<name>" is available as a cloud model. Try:\n  susan <verb> <name>:cloud` where `<verb>` is `run` or `pull`.

It is called from `showOrPullModel` (used by `susan run` and the interactive launcher) and directly from the `susan pull` command path in `cmd/cmd.go`.

当 pull 因为模型默认 tag 在仓库中不存在而失败时——通过错误文本 `pull model manifest: file does not exist` 判定——`cmd/cloud_suggest.go` 的 `pullWithCloudSuggestion` 会用 `client.Show` 探测 `<name>:cloud` 是否存在（show 请求被代理到 ollama.com，所以能回答"是否有云端版本"）。任何 show 错误都表示不建议。只适用于默认仓库上的默认 tag 名字（无显式 `:tag`、无 `--insecure`、无已有的 `:cloud`/`:local` 后缀、不是 digest）。

- 交互终端：打印 `Did you mean "<name>:cloud"?` 并用 `ConfirmPromptWithOptions` 确认；接受后拉取 `:cloud` 名字。
- 非交互（CI、脚本）：返回的 pull 错误会附加 `"<name>" is available as a cloud model. Try:\n  susan <verb> <name>:cloud`，其中 `<verb>` 是 `run` 或 `pull`。

它由 `showOrPullModel`（`susan run` 和交互式启动器用）以及 `cmd/cmd.go` 中 `susan pull` 命令路径直接调用。

### 5.6 How cloud models appear in listings / 云端模型如何出现在列表里

Status: **in this repo**.

状态：**本仓库**。

`GET /api/tags` itself is **not** modified: `ListHandler` (`server/routes.go`) returns only local manifests via `listModels()` (`server/model_list.go`), and that file contains no recommendation or cloud logic. Susan's cloud models reach listings two other ways:

1. **Daemon endpoint**: `GET /api/experimental/model-recommendations` serves the recommendation snapshot from §5.3. The desktop fetches it separately (`app/ui/app/src/api.ts`) and merges the `:cloud` entries with `/api/tags` rows client-side (`app/ui/app/src/hooks/useModels.ts`), so the picker shows local and cloud models in one list without a second daemon round-trip per model.
2. **Registry stub manifests**: `ensureCloudStub` (`cmd/cmd.go`) pulls a stub manifest for `<model>:cloud` (normalized per §3.4) when the model is not already listed. Once pulled, the stub is an ordinary local manifest and appears in `/api/tags` like any other model.

Upstream Ollama does not inject anything from a remote recommendation source into `/api/tags` either — but Susan also does not; the merge happens in the client.

`GET /api/tags` 本身**没有被修改**：`ListHandler`（`server/routes.go`）通过 `listModels()`（`server/model_list.go`）只返回本地 manifest，该文件里没有任何推荐或云端逻辑。Susan 的云端模型通过另外两条路径进入列表：

1. **daemon 端点**：`GET /api/experimental/model-recommendations` 提供 §5.3 的推荐快照。桌面端单独获取它（`app/ui/app/src/api.ts`），再把其中的 `:cloud` 条目与 `/api/tags` 的行在客户端合并（`app/ui/app/src/hooks/useModels.ts`），选择器就能在一个列表里同时显示本地和云端模型，不需要为每个模型再请求 daemon。
2. **仓库占位 manifest**：`ensureCloudStub`（`cmd/cmd.go`）在模型尚未列出时拉取 `<model>:cloud` 的占位 manifest（按 §3.4 归一化）。拉取后占位 manifest 就是普通本地 manifest，会像其他模型一样出现在 `/api/tags` 里。

上游 Ollama 同样不会把远程推荐源注入 `/api/tags`——Susan 也不会；合并发生在客户端。

### 5.7 Inference request logging and model caches / 推理请求日志与模型缓存层

Status: **in this repo**.

状态：**本仓库**。

Two smaller Susan-only additions worth noting:

1. `server/inference_request_log.go` — adds a request-body recorder `withInferenceRequestLogging` that wraps the native inference handlers. When `SUSAN_DEBUG_LOG_REQUESTS` is set (listed in §3.2), it saves incoming JSON bodies and can replay them as `curl` commands for debugging. Inherits the debug-pattern style from Ollama, but the wrapper itself is Susan-placed.

2. `server/model_caches.go` + `server/model_show_cache.go` — Susan adds in-memory caches for `GET /api/show` responses, keyed by model ref. This is what §5.3 called "model metadata cache pre-warm": the daemon primes these caches from the cloud recommendation list on startup, so Desktop's model inspector reads hot data.

两个较小但值得记录的 Susan 特有补丁：
1. `server/inference_request_log.go` — 给原生推理 handler 外层再包一层 `withInferenceRequestLogging`，当 `SUSAN_DEBUG_LOG_REQUESTS` 设置时（已在 §3.2 列出），保存入站 JSON 请求体并可转成 `curl` 便于重放调试。继承 Ollama 的调试风格，但包装层本身是 Susan 加的。
2. `server/model_caches.go` + `server/model_show_cache.go` — Susan 为 `GET /api/show` 响应加了内存缓存（以模型 ref 为 key）。这就是 §5.3 里提到的"模型信息缓存预热"：daemon 启动时从云端推荐列表预热这些缓存，桌面的模型详情面板读到的是热数据。

## 6. Local patches and kept source / 本地补丁与保留的源码

Status: **in this repo**.

状态：**本仓库**。

### 6.1 Windows and desktop server launch / Windows 与桌面启动服务

**English**

The desktop app looks up the server binary `susan` in this order. On Windows, each directory tries `susan` and then `susan.exe`. A name that already has an extension is not given a second `.exe`.

1. The directory of the desktop executable. On macOS that directory is `../Resources` beside the executable.
2. `dist/<os>`, then `dist/<os>-<arch>`, relative to the working directory.
3. `LookPath("susan")`. On Windows, Go's `LookPath` also tries `PATHEXT`.
4. The literal string `susan` when nothing was found.

A process is treated as the Susan server when the executable base name is `susan` or `susan.exe` and a later argument is `serve` or `start`. Flags are skipped.

**中文**

桌面应用按这个顺序查找服务程序 `susan`。在 Windows 上，每个目录先试 `susan`，再试 `susan.exe`。名字本身已有扩展名时，不再加第二个 `.exe`。

1. 桌面可执行文件所在目录。macOS 上是可执行文件旁边的 `../Resources`。
2. 相对工作目录的 `dist/<操作系统>`，然后是 `dist/<操作系统>-<架构>`。
3. `LookPath("susan")`。Windows 上 Go 的 `LookPath` 还会按 `PATHEXT` 查找。
4. 都找不到时，使用字面量 `susan`。

当可执行文件的基名是 `susan` 或 `susan.exe`，且后面某个参数是 `serve` 或 `start` 时，该进程被视为 Susan 服务。参数里的旗标会被跳过。

### 6.2 Desktop health check / 桌面健康检查

**English**

The health query retries, including after a failed request whose data is `undefined`. While the server is not healthy, the interval is 1000 ms. After it reports healthy, the interval stays at 5000 ms so a later crash is noticed. Polling continues in the background. `retry` is true.

**中文**

健康检查会重试，包括请求失败、数据为 `undefined` 的情况。服务还不健康时，间隔是 1000 毫秒。报告健康之后，间隔保持 5000 毫秒，以便发现后来的崩溃。后台也会继续轮询。`retry` 为真。

### 6.3 Agent, Skills, and chat TUI / Agent、Skills 与对话 TUI

**English**

Ollama commit `c2b7368d` already deleted this UI. Today's Susan still has the source and does not call it. A rebuild from that commit must copy these trees from the current Susan repository:

- `agent/`
- `cmd/agent_tui.go`
- `cmd/tui/chat/`
- `cmd/internal/filedata/`

The interactive model menu calls `launchInteractiveModel`. It does not call `GenerateAgentTUI`. Leave that call unwired.

**中文**

Ollama 提交 `c2b7368d` 已经删除这套界面。今天的 Susan 仍保留源码，但没有调用。从该提交重做时，必须从当前 Susan 仓库复制这些目录和文件：

- `agent/`
- `cmd/agent_tui.go`
- `cmd/tui/chat/`
- `cmd/internal/filedata/`

交互式模型菜单调用 `launchInteractiveModel`。它不调用 `GenerateAgentTUI`。保持这个调用不接上。

## 7. Inherited Ollama engine / 继承的 Ollama 引擎

**English**

This comes from commit `c2b7368d`. It is not Susan-authored. Use that commit's source rather than this list.

- Local model library: pull, list, show, run, create, copy, delete, and the push protocol.
- Local inference through llama.cpp and MLX. Build-time GPU backends: `cuda_v12`, `cuda_v13`, `rocm_v7_1`, `rocm_v7_2`, `vulkan`, JetPack. macOS arm64 builds Metal by default.
- CLI chat (`susan` with no arguments, and `susan run`).
- Desktop chat window on Windows and macOS.
- OpenAI-compatible HTTP API on the local daemon, plus Ollama's native `/api/*` routes.
- `susan launch` integrations present at that commit, including Claude Code, Codex, Copilot CLI, OpenCode, and OpenClaw. Their Ollama API-key setting is renamed as in section 3.2.
- The `:cloud` proxy shape. Susan points it at section 5.

**中文**

这些来自提交 `c2b7368d`。不是 Susan 编写的。用那次提交的源码，不要用这份名单重写。

- 本地模型库：pull、list、show、run、create、copy、delete，以及 push 协议。
- 通过 llama.cpp 和 MLX 做本地推理。构建期 GPU 后端：`cuda_v12`、`cuda_v13`、`rocm_v7_1`、`rocm_v7_2`、`vulkan`、JetPack。macOS arm64 默认构建 Metal。
- 命令行对话（不带参数的 `susan`，以及 `susan run`）。
- Windows 和 macOS 上的桌面对话窗口。
- 本地 daemon 上的 OpenAI 兼容 HTTP API，以及 Ollama 原生的 `/api/*` 路由。
- 该提交里已有的 `susan launch` 集成，包括 Claude Code、Codex、Copilot CLI、OpenCode 和 OpenClaw。它们的 Ollama API key 设置按第 3.2 节改名。
- `:cloud` 代理形态。Susan 按第 5 节接到自己的主机。

**Critical reminder for re-builders** — 给重做者的关键提醒：

You cannot use commit `c2b7368d`'s `server/routes.go` directly. Susan wraps the upstream inference routes with two middlewares defined in `server/cloud_proxy.go`:

- `cloudPassthroughMiddleware` — wraps `/api/generate`, `/api/chat`, `/v1/chat/completions`, `/v1/completions`. When the parsed model ref's source is cloud (§3.4), the middleware transparently forwards the request to `CloudHost()` with device signatures (§5.1), and never calls Ollama's local inference handler.
- `cloudModelPathPassthroughMiddleware` — wraps `/v1/models/:model` and similar single-model endpoints to route `foo:cloud` refs to the cloud host.

Additionally, `server/create.go` handles `:cloud` refs in two places (~line 223 and ~line 969), neither of which is a plain rejection:

- `FROM <model>:cloud` is not rejected — it is converted into a remote create: `remoteHost` defaults to `cloudTargetURL()` and the request is delegated to the remote (cloud) server API. So `susan create` can wrap a cloud model as a base layer via the platform, but the model is not imported into the local store as a `:cloud` ref.
- Manifest-list entries (`r.List`) that resolve to `:cloud` are rejected with `manifest list entries must be local models` (~line 969).

Both behaviors are Susan additions absent from `c2b7368d`. If you re-copy `c2b7368d`'s `server/create.go` verbatim you lose the cloud-source handling entirely.

你不能直接使用提交 `c2b7368d` 的 `server/routes.go`。Susan 在 `server/cloud_proxy.go` 里给上游推理路由包了两层中间件：
- `cloudPassthroughMiddleware` — 包 `/api/generate`、`/api/chat`、`/v1/chat/completions`、`/v1/completions`。当解析后的模型 ref 来源是 cloud（§3.4）时，中间件直接用设备签名代理到 `CloudHost()`（§5.1），完全不走 Ollama 的本地推理 handler。
- `cloudModelPathPassthroughMiddleware` — 包 `/v1/models/:model` 等单模型端点，把 `foo:cloud` ref 路由到云端。

另外 `server/create.go` 在两处（约行 223、行 969）处理 `:cloud` ref，都不是简单拒绝：

- `FROM <model>:cloud` 不会被拒绝——它会被转成远程创建：`remoteHost` 默认为 `cloudTargetURL()`，请求委托给远程（云端）服务端 API。所以 `susan create` 可以通过平台把云端模型作为 base layer 包装进来，但模型不会以 `:cloud` ref 形式导入本地库。
- manifest 列表条目（`r.List`）解析为 `:cloud` 时被拒绝，报 `manifest list entries must be local models`（约行 969）。

这两处都是 `c2b7368d` 里没有的 Susan 新增。如果直接拷贝 `c2b7368d` 的 `server/create.go`，云端来源处理就整体丢失。

## 8. Ollama changes not yet pulled / 尚未拉取的 Ollama 变更

**English**

These landed after `c2b7368d`. They are absent because upstream has not been merged. Do not add them when matching today's Susan.

| Ollama release / Ollama 版本 | Date / 日期 | Examples of what it added / 其中新增的例子 |
|---|---|---|
| v0.40.11 | 24 October 2026 / 2026-10-24 | macOS speech (`phonon`, `/v1/audio/speech`); d3 decision models / macOS 语音（`phonon`、`/v1/audio/speech`）；d3 决策模型 |
| v0.40.12 | 27 October 2026 / 2026-10-27 | LFM3 family; d1 2B decision models; DFlash2 draft models on MLX; OpenCode v2 launch / LFM3 系列；d1 2B 决策模型；MLX 上的 DFlash2 草稿模型；OpenCode v2 启动 |
| v0.40.13 | 29 October 2026 / 2026-10-29 | Metal unary-crash workaround / Metal 一元运算崩溃的规避 |
| v0.40.14 | 3 November 2026 / 2026-11-03 | Decoding of cloud web-search responses / 云端网页搜索响应的解码 |
| v0.40.15 | 3 November 2026 / 2026-11-03 | MiMo V2.6; AutoTrust decision models; Kimi Code CLI launch; concurrent requests for recurrent and vision GGUF models / MiMo V2.6；AutoTrust 决策模型；Kimi Code CLI 启动；循环和视觉 GGUF 模型的并发请求 |
| v0.40.16 | 9 November 2026 / 2026-11-09 | Ripple preview in the MLX runner / MLX runner 的 Ripple 预览 |
| v0.40.17 | 21 November 2026 / 2026-11-21 | Inkling 2 Mini; MLX and MLX-C version bump / Inkling 2 Mini；MLX 与 MLX-C 版本升级 |
| v0.40.18 | 24 November 2026 / 2026-11-24 | Faster Inkling 2 Metal decode, prefill, and draft rounds; llama.cpp bump; JetPack 5 support removed upstream / 更快的 Inkling 2 Metal 解码、预填充和草稿轮次；llama.cpp 升级；上游移除了 JetPack 5 支持 |
| v0.40.19 | 26 November 2026 / 2026-11-26 | Faster short Inkling histories; compacted Engram history buffers; llama-server bump / 更快的短 Inkling 历史；压缩的 Engram 历史缓冲；llama-server 升级 |
| v0.40.20-rc0 | 28 November 2026 / 2026-11-28 | Further llama-server bump. Pre-release. / 再次升级 llama-server。预发布。 |

**中文**

这些变更在 `c2b7368d` 之后进入 Ollama。本代码树里没有它们，是因为还没有合并上游。要和今天的 Susan 一致，就不要把它们加进来。

## 9. Client work that is not implemented / 客户端里还没有的工作

**English**

These are easy to add by mistake. Today's client does not do them.

| Item / 项 | What exists today / 今天的实际情况 |
|---|---|
| Daemon reads `SUSAN_API_KEY` and calls the platform with `Bearer sk-susan-...` / daemon 读取 `SUSAN_API_KEY`，用 `Bearer sk-susan-...` 调用平台 | Not implemented. `SUSAN_API_KEY` is only the renamed variable in section 3.2. Local `:cloud` uses the device signature in section 5.1. / 没有实现。`SUSAN_API_KEY` 只是第 3.2 节那个改名变量。本地 `:cloud` 使用第 5.1 节的设备签名。 |
| `registry.susan.com` as the default pull host / 把 `registry.susan.com` 当作默认 pull 主机 | Not implemented. Pull uses `registry.ollama.ai`. / 没有实现。pull 使用 `registry.ollama.ai`。 |
| Opening user push to a Susan registry / 向 Susan 仓库开放用户 push | The push protocol and the reserved-namespace check exist. The default registry is still Ollama's. / push 协议和保留命名空间检查已经存在。默认仓库仍是 Ollama 的。 |
| Renaming `X-Ollama-Client-Version` / 重命名 `X-Ollama-Client-Version` | Not done. Section 3.1. / 还没有做。见第 3.1 节。 |
| Renaming `disable_ollama_cloud` / 重命名 `disable_ollama_cloud` | Not done. Section 3.1. / 还没有做。见第 3.1 节。 |
| Website, Model Hub, docs site, web chat / 官网、Model Hub、文档站、网页对话 | Not in this repository. / 不在本仓库。 |

**中文**

这些内容很容易被误加进去。今天的客户端没有做。

## 10. Source notes / 依据

**English**

- `envconfig/config.go` — `SUSAN_*`, port `14343`, `~/.susan/models`, `server.json`.
- `auth/platform/` — device flow, `auth.json`, Bearer account calls.
- `auth/auth.go`, `cmd/cmd.go` `initializeKeypair` — Ed25519 key and signature format.
- `server/signin_device.go`, `server/account.go`, `server/routes.go` — local sign-in API and client names.
- `server/cloud_proxy.go` — proxy target, `ts` signature, `X-Ollama-Client-Version`.
- `api/errors.go`, `cmd/cloud_upgrade.go`, `cmd/launch/account.go` — upgrade classification and URLs.
- `server/model_recommendations.go`, `cmd/cmd.go` `ensureCloudStub` — recommendations and stubs.
- `types/model/reserved.go` — reserved namespaces.
- `internal/modelref/modelref.go`, `server/model_resolver.go` — `:cloud` / `:local` suffix parsing, ref normalization (§3.4).
- `internal/proxy/codex_desktop.go`, `internal/proxy/claude_desktop*.go`, `server/codex_proxy.go` — Codex / Claude Desktop reverse proxy (§3.5).
- `cmd/cloud_suggest.go` — CLI pull-failure cloud recommendation prompt (§5.5).
- `server/routes.go` `ListHandler` + `server/model_list.go` — `/api/tags` returns local manifests only; no cloud injection (§5.6).
- `server/model_caches.go`, `server/model_show_cache.go` — `/api/show` response caches (§5.7).
- `server/inference_request_log.go` — inference body logger wrapper (§5.7).
- `server/create.go` — `:cloud` ref rejection guard.
- `llm/llama_server.go` — `SUSAN_API_KEY` reaches llama-server via `os.Environ()` inheritance in `SetupLlamaServerCommandEnv`.
- `auth/credentials_windows.go` / `credentials_other.go` — Windows ACL vs POSIX `0600` for `auth.json`.
- `api/client.go` — `ClientKindHeader` constant for `X-Susan-Client`.
- `app/cmd/app/app_windows.go` `registerSusanURLScheme`, `app/cmd/app/app.go` `parseURLScheme`, `app/ollama.iss` — `susan://` scheme registration (§3.6).
- `app/server/server.go`, `app/ui/app/src/hooks/useHealth.ts` — server lookup and health poll.
- `app/store/store.go`, `internal/onboarding/app_state.go`, `app/updater/` — data and update paths.
- `product/recordUpstreamMerge.txt` — Agent/TUI kept unwired.
- Git: `275be9a2` merges upstream `c2b7368d`.

Ollama release notes for section 8: tags `v0.40.11` through `v0.40.19`, and the `v0.40.20-rc0` workflow run, on `github.com/ollama/ollama`.

**中文**

- `envconfig/config.go`：`SUSAN_*`、端口 `14343`、`~/.susan/models`、`server.json`。
- `auth/platform/`：设备登录、`auth.json`、Bearer 账号调用。
- `auth/auth.go`、`cmd/cmd.go` 的 `initializeKeypair`：Ed25519 密钥和签名格式。
- `server/signin_device.go`、`server/account.go`、`server/routes.go`：本地登录 API 和客户端名字。
- `server/cloud_proxy.go`：代理目标、`ts` 签名、`X-Ollama-Client-Version`。
- `api/errors.go`、`cmd/cloud_upgrade.go`、`cmd/launch/account.go`：升级分类和链接。
- `server/model_recommendations.go`、`cmd/cmd.go` 的 `ensureCloudStub`：推荐和占位清单。
- `types/model/reserved.go`：保留命名空间。
- `internal/modelref/modelref.go`、`server/model_resolver.go`：`:cloud`/`:local` 后缀解析与规范化（§3.4）。
- `internal/proxy/codex_desktop.go`、`internal/proxy/claude_desktop*.go`、`server/codex_proxy.go`：Codex/Claude Desktop 反向代理（§3.5）。
- `cmd/cloud_suggest.go`：pull 失败时云端推荐提示（§5.5）。
- `server/routes.go` 的 `ListHandler` + `server/model_list.go`：`/api/tags` 只返回本地 manifest，不注入云端模型（§5.6）。
- `server/model_caches.go`、`server/model_show_cache.go`：`/api/show` 响应缓存（§5.7）。
- `server/inference_request_log.go`：推理请求体日志包装层（§5.7）。
- `server/create.go`：对 `:cloud` 模型 ref 的拒绝检查。
- `llm/llama_server.go`：`SUSAN_API_KEY` 经 `SetupLlamaServerCommandEnv` 的 `os.Environ()` 继承传给 llama-server。
- `auth/credentials_windows.go` / `credentials_other.go`：Windows ACL 与 POSIX `0600` 两套 `auth.json` 权限实现。
- `api/client.go`：`X-Susan-Client` 头名常量 `ClientKindHeader`。
- `app/cmd/app/app_windows.go` 的 `registerSusanURLScheme`、`app/cmd/app/app.go` 的 `parseURLScheme`、`app/ollama.iss`：`susan://` 协议注册（§3.6）。
- `app/server/server.go`、`app/ui/app/src/hooks/useHealth.ts`：服务查找和健康轮询。
- `app/store/store.go`、`internal/onboarding/app_state.go`、`app/updater/`：数据和更新路径。
- `product/recordUpstreamMerge.txt`：Agent/TUI 保留但不调用。
- Git：`275be9a2` 合并了上游 `c2b7368d`。

第 8 节的 Ollama 发行说明：`github.com/ollama/ollama` 上的标签 `v0.40.11` 至 `v0.40.19`，以及 `v0.40.20-rc0` 的 workflow 记录。
