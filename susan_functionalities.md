# Susan functionalities / Susan 功能清单

This file is the client-side rebuild list for Susan. Susan is a secondary product on the open-source project [Ollama](https://github.com/ollama/ollama). Start from Ollama commit `c2b7368d` and apply everything in sections 3 through 6. That produces the Susan behavior that exists in this repository today, including the HTTP calls this client makes to a Susan platform. Sections added after 2 December 2026 record later client work that is already in this tree: local daemon-token auth, desktop UI, launch integrations, and related files.

The platform service itself (accounts, web pages, billing storage, cloud GPU runtime) is out of scope. This file records only the request and response fields the Susan client sends and expects.

本文件是 Susan 客户端的重做清单。Susan 是开源项目 [Ollama](https://github.com/ollama/ollama) 上的二次产品。从 Ollama 提交 `c2b7368d` 开始，做完第 3 节到第 6 节，就得到本仓库今天已经有的 Susan 行为，包括这个客户端发给 Susan 平台的 HTTP 调用。2026 年 12 月 2 日之后补进的小节，记录本代码树里已经有的后续客户端工作：本地 daemon token 认证、桌面界面、启动集成和相关文件。

平台服务本身（账号存储、网页、计费库、云端 GPU 运行时）不在范围内。本文件只记录 Susan 客户端发出和期待的请求、响应字段。

Comparison date: 24 December 2026. The previous comparison date was 2 December 2026.

对照日期：2026 年 12 月 24 日。上一次对照日期是 2026 年 12 月 2 日。

## 1. How to read this list / 如何阅读

**English**

| Status | Meaning |
|---|---|
| In this repo | Implemented in the Susan client (CLI, desktop app, local daemon). |
| Client contract | HTTP the daemon sends to `{SUSAN_CLOUD_HOST}`. The server that answers it is not specified here. |
| Not in this client | Decided later, or still an Ollama name in this tree. Do not add it when matching today's Susan. |

Section 7 names the Ollama engine that comes along with commit `c2b7368d`. Do not reimplement that engine from this file. Section 8 is later Ollama work; some of those surfaces are already in this tree, and the rest are still absent.

**中文**

| 状态 | 含义 |
|---|---|
| 本仓库 | 已在 Susan 客户端实现（命令行、桌面应用、本地 daemon）。 |
| 客户端契约 | daemon 发给 `{SUSAN_CLOUD_HOST}` 的 HTTP。应答它的服务端不在本文规定。 |
| 本客户端没有 | 以后才做，或本代码树里仍沿用的 Ollama 名字。要做成今天的 Susan，就不要额外加上。 |

第 7 节是提交 `c2b7368d` 自带的 Ollama 引擎。不要凭本文件重写那个引擎。第 8 节是更晚的 Ollama 变更；其中一部分已经在本代码树里，其余仍然没有。

## 2. Version baseline / 版本基线

**English**

This tree last contains Ollama commit `c2b7368d` (8 October 2026, Ollama pull request #18879). Susan recorded that merge on 9 October 2026 (`275be9a2`, brought to `main` by pull request #17).

That commit is older than Ollama `v0.40.11` (24 October 2026). As of 2 December 2026, public Ollama stable is **v0.40.19** (26 November 2026). **v0.40.20-rc0** was built on 28 November 2026. This checkout has not recorded a full merge of `v0.40.11` through `v0.40.19`. Some later surfaces are already present; see section 8.

`origin` is `https://github.com/AlbertLi255/Susan.git`. No `upstream` remote is configured. The Go module path remains `github.com/ollama/ollama`. CMake cache variables remain `OLLAMA_*`. The Docker build context directory remains `/go/src/github.com/ollama/ollama`, and native libraries remain under `lib/ollama`. The image binary is `/bin/susan`.

**中文**

本代码树最后包含的 Ollama 提交是 `c2b7368d`（2026 年 10 月 8 日，Ollama pull request #18879）。Susan 在 2026 年 10 月 9 日记录了这次合并（`275be9a2`，经 pull request #17 进入 `main`）。

该提交早于 Ollama `v0.40.11`（2026 年 10 月 24 日）。截至 2026 年 12 月 2 日，Ollama 公开稳定版是 **v0.40.19**（2026 年 11 月 26 日）。**v0.40.20-rc0** 于 2026 年 11 月 28 日构建。本次检出没有记录把 `v0.40.11` 至 `v0.40.19` 整段合并进来。其中一部分后续能力已经在树里，见第 8 节。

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
| Windows tray title / Windows 托盘标题 | First-run notification title `Susan is running`, message `Click here to get started`. Tray menu items are in section 6.4. / 首次通知标题 `Susan is running`，正文 `Click here to get started`。托盘菜单见第 6.4 节。 |
| Brand assets / 品牌资源 | Windows/macOS icons `app/assets/susan.ico`, `susan_tray.ico`, `susan_tray_upgrade.ico`; installer bitmap `setup.bmp`; desktop welcome image `app/ui/app/public/hello.png`; mark `susan.svg`. / Windows/macOS 图标 `app/assets/susan.ico`、`susan_tray.ico`、`susan_tray_upgrade.ico`；安装器位图 `setup.bmp`；桌面欢迎图 `app/ui/app/public/hello.png`；标志 `susan.svg`。 |
| Desktop UI listen / 桌面 UI 监听 | Release UI server binds `127.0.0.1:0` (ephemeral port). Development mode binds `127.0.0.1:3001`. Vite, when used, is `5173`. / 发布模式 UI 服务绑 `127.0.0.1:0`（临时端口）。开发模式绑 `127.0.0.1:3001`。使用 Vite 时是 `5173`。 |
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

Every former `OLLAMA_*` runtime variable is `SUSAN_*` with the same meaning. CMake variables such as `OLLAMA_LLAMA_BACKENDS` stay `OLLAMA_*`. An empty or invalid `SUSAN_CLOUD_HOST` is described in section 4.1. Sign-in, cloud inference, and model recommendations all use that same fallback.

**中文**

原来的每个 `OLLAMA_*` 运行时变量都改成了同含义的 `SUSAN_*`。`OLLAMA_LLAMA_BACKENDS` 这类 CMake 变量保持 `OLLAMA_*`。空的或非法的 `SUSAN_CLOUD_HOST` 见第 4.1 节。登录、云端推理和模型推荐都走同一条回退。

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
| `SUSAN_CLOUD_HOST` | Account, device sign-in, and cloud metadata base URL. Default when unset: `https://www.hisusan.cn`. / 账号、设备登录和云端元数据的基址。未设置时默认 `https://www.hisusan.cn`。 |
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
| `SUSAN_DOT_COM_URL` | Susan website origin for upgrade links, account pages, avatar URLs, and the Device Flow verification-host allowlist. Default when unset: `https://www.hisusan.cn`. Desktop UI reads the same default through `VITE_SUSAN_DOT_COM_URL`. / Susan 官网源，用于升级链接、账户页、头像 URL 和 Device Flow 验证主机白名单。未设置时默认 `https://www.hisusan.cn`。桌面 UI 通过 `VITE_SUSAN_DOT_COM_URL` 读同一默认值。 |
| `SUSAN_CORS` | Desktop UI CORS switch. Development mode sets it to `1`. / 桌面 UI 的 CORS 开关。开发模式会把它设为 `1`。 |
| `SUSAN_APP_DB_PATH` | Development-only desktop database path override. / 仅开发用的桌面数据库路径覆盖。 |
| `SUSAN_SKILLS` | Overrides the user-level Susan skills directory used by the unwired Agent TUI. Default `~/.susan/skills`. / 覆盖未接线 Agent TUI 使用的用户级 Susan skills 目录。默认 `~/.susan/skills`。 |
| `SUSAN_AGENT_DISABLE_SHELL` | When set, the unwired Agent TUI does not register `bash` / `powershell`. / 设置后，未接线的 Agent TUI 不注册 `bash` / `powershell`。 |
| `SUSAN_AGENT_DISABLE_WEBSEARCH` | When set, the unwired Agent TUI does not register `web_search` / `web_fetch`. / 设置后，未接线的 Agent TUI 不注册 `web_search` / `web_fetch`。 |

Test-only names, not product settings: `SUSAN_TEST_MODEL`, `SUSAN_TEST_EXISTING`, `SUSAN_TEST_LOG_SERVER`, `SUSAN_TEST_HOST_OS`, `SUSAN_TEST_HOST_ARCH`, `SUSAN_MAX_VRAM`, `SUSAN_LIBRARY_PATH`, `SUSAN_LAUNCH_DSH_API_KEY`. The last of those is a local placeholder written into the DeepSeek Harness launch config. It is not a platform credential.

仅测试使用、不是产品设置：`SUSAN_TEST_MODEL`、`SUSAN_TEST_EXISTING`、`SUSAN_TEST_LOG_SERVER`、`SUSAN_TEST_HOST_OS`、`SUSAN_TEST_HOST_ARCH`、`SUSAN_MAX_VRAM`、`SUSAN_LIBRARY_PATH`、`SUSAN_LAUNCH_DSH_API_KEY`。最后一个是写进 DeepSeek Harness 启动配置的本地占位符，不是平台凭据。

**About `SUSAN_API_KEY` propagation** / **关于 `SUSAN_API_KEY` 的传递**：This variable reaches the `llama-server` subprocess by environment inheritance: `SetupLlamaServerCommandEnv` in `llm/llama_server.go` sets `cmd.Env = os.Environ()`, so whatever the daemon was started with is passed through wholesale. There is no explicit `os.Setenv` for it anywhere. The daemon never reads it for its own platform calls. All account / device / signature requests from the daemon use either Bearer tokens (§4.4) or Ed25519 device signatures (§5.1). This is why §9 lists "daemon calls the platform with Bearer `sk-susan-...`" as a common mistake to avoid.

**关于 `SUSAN_API_KEY` 的传递**：这个变量是靠环境继承到达 `llama-server` 子进程的：`llm/llama_server.go` 的 `SetupLlamaServerCommandEnv` 执行 `cmd.Env = os.Environ()`，daemon 启动时的整个环境原样传给子进程。代码里没有任何地方显式 `os.Setenv` 它。daemon 本身从不读取它。daemon 调用 Susan 平台的所有账号/设备/签名请求要么用 Bearer 令牌（§4.4），要么用 Ed25519 设备签名（§5.1）。这也是 §9 把"daemon 用 `Bearer sk-susan-...` 调平台"列为常见误加项的原因。

There is no `SUSAN_REGISTRY_HOST`. Default pull and push use `registry.ollama.ai` (`manifest` default public host). `SUSAN_CLOUD_HOST` does not change that host. The client also recognizes `registry.hisusan.cn`; a push to that host is refused. See section 5.8.

没有 `SUSAN_REGISTRY_HOST`。默认 pull 和 push 使用 `registry.ollama.ai`（`manifest` 的默认公共主机）。`SUSAN_CLOUD_HOST` 不改变这个主机。客户端还会识别 `registry.hisusan.cn`；向该主机 push 会被拒绝。见第 5.8 节。

### 3.3 Files on disk / 磁盘上的文件

A new install does not migrate an existing Ollama directory.

新安装不迁移已有的 Ollama 目录。

| Path / 路径 | Contents / 内容 |
|---|---|
| `$HOME/.susan/models` | Model store. / 模型库。 |
| `$HOME/.susan/id_ed25519` | OpenSSH Ed25519 private key. Created on `susan serve` when missing, mode `0600`. The CLI prints `Couldn't find '~/.susan/id_ed25519'. Generating new private key.` before writing it — this is not silent. / OpenSSH Ed25519 私钥。`susan serve` 发现缺失时生成，权限 `0600`。生成前 CLI 会打印一行 `Couldn't find '~/.susan/id_ed25519'. Generating new private key.` — 不是静默操作。 |
| `$HOME/.susan/id_ed25519.pub` | OpenSSH authorized-key line `ssh-ed25519 ...`. Sent as `public_key`. / OpenSSH 公钥行 `ssh-ed25519 ...`。作为 `public_key` 发送。 |
| `$HOME/.susan` | Data root. Created as `0700` on POSIX. Windows writes a protected DACL granting the current user and local SYSTEM. Login refuses to continue when the directory cannot be secured. / 数据根目录。POSIX 上建成 `0700`。Windows 写入保护 DACL，授予当前用户和本机 SYSTEM。目录无法加固时，登录拒绝继续。 |
| `$HOME/.susan/auth.json` | Platform session. Fields: `version` (always `1`), `cloud_host`, `token_type`, `access_token`, `refresh_token`, `expires_at`, `device_name`. A file whose `cloud_host` is not the current cloud host is ignored. On POSIX, permissions wider than `0600` are tightened. On Windows, `auth/platform/credentials_windows.go` writes a protected DACL for the current user and local SYSTEM. A DACL or chmod failure blocks save and load. POSIX `credentials_other.go` is compiled out on Windows. / 平台会话。字段：`version`（固定 `1`）、`cloud_host`、`token_type`、`access_token`、`refresh_token`、`expires_at`、`device_name`。`cloud_host` 与当前云主机不一致时忽略。POSIX 上宽于 `0600` 的权限会被收紧。Windows 上走 `auth/platform/credentials_windows.go`，写入当前用户和本机 SYSTEM 的保护 DACL。DACL 或 chmod 失败则保存和加载都失败。POSIX 版 `credentials_other.go` 在 Windows 上不编译。 |
| `$HOME/.susan/daemon.token` | Local daemon account-API secret. 32 random bytes, hex-encoded, one trailing newline. Created on `susan serve` when missing. POSIX `0600`; Windows same DACL as `auth.json`. The value is never logged. / 本地 daemon 账号接口密钥。32 字节随机数，十六进制，末尾一个换行。`susan serve` 发现缺失时生成。POSIX `0600`；Windows 与 `auth.json` 同一套 DACL。该值从不写入日志。 |
| `$HOME/.susan/history` | CLI readline history, unless `SUSAN_NOHISTORY` is set. / 命令行 readline 历史。设置了 `SUSAN_NOHISTORY` 则不写。 |
| `$HOME/.susan/skills/` | User-level Susan skills for the unwired Agent TUI. Overridable with `SUSAN_SKILLS`. Also scanned: `~/.agents/skills/`, `<project>/.agents/skills/`, `<project>/.susan/skills/`. / 未接线 Agent TUI 的用户级 Susan skills。可用 `SUSAN_SKILLS` 覆盖。同时扫描：`~/.agents/skills/`、`<project>/.agents/skills/`、`<project>/.susan/skills/`。 |
| `$HOME/.susan/launch/` | Launch-integration state, including Codex/ChatGPT restore files, DeepSeek Harness, and Muse config. / 启动集成状态，包括 Codex/ChatGPT 恢复文件、DeepSeek Harness 和 Muse 配置。 |
| `$HOME/.susan/onboarding-v1.completed` | Welcome/onboarding completion marker shared by CLI and desktop. / 命令行和桌面共用的欢迎/引导完成标记。 |
| `$HOME/.susan/server.json` | Optional. Field `disable_ollama_cloud`. / 可选。字段 `disable_ollama_cloud`。 |
| `$HOME/.susan/cache/model-recommendations-<host>.json` | Recommendation snapshot, always named by `CloudHost()` hostname. `:` becomes `_`, and `[` `]` are removed. Example: default yields `model-recommendations-www_hisusan_cn.json`; `127.0.0.1:8000` yields `model-recommendations-127.0.0.1_8000.json`. / 推荐快照文件，始终按 `CloudHost()` 主机名命名。`:` 换成 `_`，去掉 `[` 和 `]`。例如：默认值生成 `model-recommendations-www_hisusan_cn.json`；`127.0.0.1:8000` 生成 `model-recommendations-127.0.0.1_8000.json`。 |
| `$HOME/.susan/config.json` | Linux desktop legacy config. / Linux 桌面的旧配置。 |
| `$HOME/.susan/db.sqlite` | Linux desktop database. / Linux 桌面数据库。 |
| `$HOME/.susan/logs/server.log` | macOS server log. / macOS 服务日志。 |
| `$HOME/.susan/logs/app.log` | macOS desktop app log. / macOS 桌面应用日志。 |
| `$HOME/Library/Application Support/Susan/susan.pid` | macOS server pid. / macOS 服务 pid。 |
| `$HOME/Library/Application Support/Susan/db.sqlite` | macOS desktop database. / macOS 桌面数据库。 |
| `$HOME/Library/Application Support/Susan/config.json` | macOS legacy config. / macOS 旧配置。 |
| `%LOCALAPPDATA%\Susan\susan.pid` | Windows server pid. / Windows 服务 pid。 |
| `%LOCALAPPDATA%\Susan\server.log` | Windows server log. / Windows 服务日志。 |
| `%LOCALAPPDATA%\Susan\app.log` | Windows desktop app log. / Windows 桌面应用日志。 |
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

### 3.7 Loopback Host guard / 回环 Host 防护

Status: **in this repo**.

状态：**本仓库**。

When the daemon listen address is loopback, `allowedHostsMiddleware` in `server/routes.go` rejects a request whose `Host` is not empty, `localhost`, loopback, private, unspecified, a local interface address, `*.localhost` / `*.local` / `*.internal`, or the machine hostname. The rejection is HTTP 403. An allowed `OPTIONS` is aborted with HTTP 204. Binding `SUSAN_HOST` to a non-loopback address skips this guard.

daemon 监听地址是回环时，`server/routes.go` 的 `allowedHostsMiddleware` 会拒绝 `Host` 不是空、`localhost`、回环、私网、未指定、本机网卡地址、`*.localhost` / `*.local` / `*.internal` 或机器主机名的请求。拒绝是 HTTP 403。被允许的 `OPTIONS` 以 HTTP 204 中止。把 `SUSAN_HOST` 绑到非回环地址时，这道防护不生效。

## 4. Sign-in and the platform client contract / 登录与平台客户端契约

Status: the local API and the HTTP caller are **in this repo**. The paths below are the **client contract**.

状态：本地 API 和发起 HTTP 的代码在**本仓库**。下面的路径是**客户端契约**。

### 4.1 Who calls whom / 谁调用谁

**English**

CLI and Desktop call only `127.0.0.1:14343`. Only the daemon calls `{cloud}`.

`CloudHost()` rules:

- Unset: `https://www.hisusan.cn`.
- Accepted: any `https` host with no path, query, fragment, or userinfo, including `https://www.hisusan.cn` and `https://api.hisusan.cn`. Loopback hosts may use `http`, for example `http://127.0.0.1:8000`, `http://localhost:8000`, `http://[::1]:8000`.
- Rejected, then the default `https://www.hisusan.cn` is used: non-loopback `http://`, any path, query, fragment, or userinfo, a missing scheme, or a scheme other than `http`/`https`. A warning is logged.
- **There is no longer a separate `CloudHostConfigured()` gate.** Sign-in, cloud inference and model-recommendations all use the same fallback: the default cloud host. An unset `SUSAN_CLOUD_HOST` still targets `https://www.hisusan.cn` and device sign-in proceeds normally (no HTTP 400). `CloudHostConfigured()` still exists in `envconfig/config.go` and is unused.

**中文**

命令行和桌面端只访问 `127.0.0.1:14343`。只有 daemon 访问 `{cloud}`。

`CloudHost()` 的规则：

- 未设置：`https://www.hisusan.cn`。
- 接受：任何没有路径、查询、片段或 userinfo 的 `https` 主机，包括 `https://www.hisusan.cn` 和 `https://api.hisusan.cn`。回环主机可以用 `http`，例如 `http://127.0.0.1:8000`、`http://localhost:8000`、`http://[::1]:8000`。
- 拒绝后使用默认 `https://www.hisusan.cn`：非回环的 `http://`，任何路径、查询、片段或 userinfo，缺少协议，或不是 `http`/`https`。会记一条警告。
- **不再有独立的 `CloudHostConfigured()` 门禁。** 登录、云端推理和模型推荐都走同一条回退逻辑：默认云主机。未设置 `SUSAN_CLOUD_HOST` 时仍走 `https://www.hisusan.cn`，设备登录正常发起（不再返回 HTTP 400）。`CloudHostConfigured()` 仍留在 `envconfig/config.go`，但已经没有调用点。
- 云端推理的 401 仍可能发起设备登录。那条路径调用 `CloudHost()`，所以变量未设置时目标是 `https://www.hisusan.cn`。

### 4.2 Local API / 本地 API

| Call / 调用 | Body and result / 正文与结果 |
|---|---|
| `POST /api/signin/device` | JSON `{"client_name":"...","force":false}`. CLI sends `client_name` `Susan CLI`. Desktop sends `Susan Desktop`. `force` true abandons a live pending flow. Success JSON is the status object in 4.3. It never contains `device_code`, `access_token`, or `refresh_token`. Platform unreachable: HTTP 502 `could not reach Susan platform: ...`. / JSON `{"client_name":"...","force":false}`。命令行的 `client_name` 是 `Susan CLI`。桌面是 `Susan Desktop`。`force` 为真时放弃进行中的流程。成功 JSON 是第 4.3 节的状态对象。绝不包含 `device_code`、`access_token`、`refresh_token`。平台不可达：HTTP 502，`could not reach Susan platform: ...`。 |
| `GET /api/signin/device` | Same status object. / 同一个状态对象。 |
| `POST /api/me` | See 4.5. / 见第 4.5 节。 |
| `POST /api/signout` | Optional JSON `{"revoke":true}`. See 4.6. / 可选 JSON `{"revoke":true}`。见第 4.6 节。 |
| `DELETE /api/user/keys/:encodedKey` | Deprecated alias of `POST /api/signout`. Same daemon-token requirement. / `POST /api/signout` 的废弃别名。同样要求 daemon token。 |

These local account calls, plus `GET /api/balance` and `GET /api/usage` in section 4.2.1, require `X-Susan-Daemon-Token`. See section 4.2.2.

这些本地账号调用，以及第 4.2.1 节的 `GET /api/balance` 和 `GET /api/usage`，都要求 `X-Susan-Daemon-Token`。见第 4.2.2 节。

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

All five routes are local-only. They do not exist upstream Ollama. `GET /api/balance` and `GET /api/usage` also require `X-Susan-Daemon-Token` (section 4.2.2). `GET /api/status` and the two experimental web routes do not.

这五个路由都是 Susan 新增的，上游 Ollama 没有。`GET /api/balance` 和 `GET /api/usage` 也要求 `X-Susan-Daemon-Token`（第 4.2.2 节）。`GET /api/status` 和两个实验性网页路由不要求。

### 4.2.2 Local daemon token / 本地 daemon token

Status: **in this repo**.

状态：**本仓库**。

Account routes on the local daemon are not open to every process that can reach `127.0.0.1:14343`. They require header `X-Susan-Daemon-Token` (`platform.DaemonTokenHeader`).

本地 daemon 上的账号路由不对每一个能访问 `127.0.0.1:14343` 的进程开放。它们要求请求头 `X-Susan-Daemon-Token`（`platform.DaemonTokenHeader`）。

| Item / 项 | Behavior / 行为 |
|---|---|
| File / 文件 | `$HOME/.susan/daemon.token`, created by `platform.EnsureDaemonToken()` during `server.Serve()`. / `$HOME/.susan/daemon.token`，由 `server.Serve()` 期间的 `platform.EnsureDaemonToken()` 生成。 |
| Routes / 路由 | `POST /api/me`, `POST /api/signout`, `GET` and `POST /api/signin/device`, `GET /api/balance`, `GET /api/usage`, `DELETE /api/user/keys/:encodedKey`. / 上述路径。 |
| Missing or wrong token / 缺少或错误 token | Non-`OPTIONS` returns HTTP 401 `{"error":"unauthorized"}`. The handler does not run. Comparison is constant-time. / 非 `OPTIONS` 返回 HTTP 401 `{"error":"unauthorized"}`。handler 不执行。比较是常数时间。 |
| Account CORS / 账号 CORS | If `Origin` is set and is not an exact entry in `SUSAN_ORIGINS`, CORS headers are stripped. An unset or empty `SUSAN_ORIGINS` allows no Origin on these routes. `http://localhost:9999` therefore cannot read account responses. Model routes such as `GET /api/tags` keep the wider localhost CORS. / 若设置了 `Origin` 且不是 `SUSAN_ORIGINS` 里的精确项，就去掉 CORS 头。未设置或空的 `SUSAN_ORIGINS` 时，这些路由不允许任何 Origin。因此 `http://localhost:9999` 读不到账号响应。`GET /api/tags` 这类模型路由仍使用更宽的 localhost CORS。 |
| CLI / Go client / 命令行与 Go 客户端 | `api.Client.attachDaemonToken` reads the file and sets the header only when the daemon host is local (`localhost`, loopback, or unspecified bind). / `api.Client.attachDaemonToken` 只在 daemon 主机是本机（`localhost`、回环或未指定绑定）时读文件并设置该头。 |
| Desktop UI proxy / 桌面 UI 代理 | Browser JavaScript never sees the token. `injectDaemonAccountAuth` in `app/ui/ui.go` drops any incoming token header, loads the file for local account paths, sets the header, and deletes `Origin`. Proxied `POST /api/me`, `POST /api/signout`, and `GET`/`POST /api/signin/device` also require the UI session cookie `token`, a matching daemon token header from a native caller, or in development mode Origin `http://localhost:5173` / `http://127.0.0.1:5173`. Otherwise the UI proxy returns HTTP 403 `{"error":"Token is required"}`. / 浏览器 JS 看不到 token。`app/ui/ui.go` 的 `injectDaemonAccountAuth` 先丢掉入站 token 头，再对本地账号路径读文件、设置该头，并删除 `Origin`。被代理的 `POST /api/me`、`POST /api/signout`、`GET`/`POST /api/signin/device` 还要求 UI 会话 cookie `token`、本地调用方带来的匹配 daemon token，或开发模式下 Origin 为 `http://localhost:5173` / `http://127.0.0.1:5173`。否则 UI 代理返回 HTTP 403 `{"error":"Token is required"}`。 |

Model, inference, pull, and `/api/status` routes do not use this token.

模型、推理、pull 和 `/api/status` 路由不使用这个 token。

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

`POST /api/me` first requires `X-Susan-Daemon-Token` (section 4.2.2). After that:

`POST /api/me` 先要求 `X-Susan-Daemon-Token`（第 4.2.2 节）。之后：

| Condition / 条件 | Local response / 本地响应 |
|---|---|
| Missing or wrong daemon token / 缺少或错误的 daemon token | HTTP 401 `{"error":"unauthorized"}`. / HTTP 401 `{"error":"unauthorized"}`。 |
| No `auth.json`, or `cloud_host` does not match | HTTP 401 `{"error":"unauthorized"}`. Device Flow is not started. `signin_url` is omitted. Clients that need a login link call `POST /api/signin/device`. / HTTP 401 `{"error":"unauthorized"}`。不启动 Device Flow。不带 `signin_url`。需要登录链接的客户端去调 `POST /api/signin/device`。 |
| Profile or token store fails | HTTP 503 `{"error":"account unavailable"}`. / HTTP 503 `{"error":"account unavailable"}`。 |
| Profile HTTP 401 | HTTP 401 `{"error":"unauthorized"}`, same shape as signed-out. / HTTP 401 `{"error":"unauthorized"}`，形状与未登录相同。 |
| Profile HTTP 5xx or other non-2xx | HTTP 503 `account unavailable`. / HTTP 503 `account unavailable`。 |
| Success | HTTP 200 `{"id":"<uuid>","email":"...","name":"<username>","plan":"<plan or empty>"}`. An expired Pro plan is whatever string the overview returns; this client does not rewrite it. A failed overview leaves `plan` as `""`. / HTTP 200 `{"id":"<uuid>","email":"...","name":"<username>","plan":"<套餐或空字符串>"}`。过期 Pro 是 overview 返回的原字符串，客户端不改写。overview 失败时 `plan` 为 `""`。 |

Cloud inference 401 still starts Device Flow and may add `signin_url` (section 4.7). The client name on that link is:

云端推理的 401 仍会启动 Device Flow，并可能补上 `signin_url`（第 4.7 节）。该链接上的客户端名字是：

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

`POST /api/signout` first requires `X-Susan-Daemon-Token` (section 4.2.2). With no body it deletes `auth.json` and resets the in-memory flow so a poller cannot write credentials again. Response: `{"status":"signed out"}`.

`POST /api/signout` 先要求 `X-Susan-Daemon-Token`（第 4.2.2 节）。不带正文时删除 `auth.json`，并重置内存中的流程，避免轮询器再次写回凭据。响应：`{"status":"signed out"}`。

`{"revoke":true}` first lists devices and `DELETE`s the one with this public key. Revoke failure is HTTP 502 `could not revoke device: ...` and local credentials stay. Missing credentials are HTTP 401 `you are not currently signed in`.

Desktop Settings Sign out (`disconnectUser` in `app/ui/app/src/api.ts`) and Windows tray Sign out both send `{"revoke":true}`. CLI `susan logout` still sends revoke only when `--revoke` is present.

`{"revoke":true}` 会先列出设备，再 `DELETE` 公钥匹配的那一台。注销失败是 HTTP 502 `could not revoke device: ...`，本地凭据保留。没有凭据是 HTTP 401 `you are not currently signed in`。

桌面设置页的 Sign out（`app/ui/app/src/api.ts` 的 `disconnectUser`）和 Windows 托盘的 Sign out 都发送 `{"revoke":true}`。命令行 `susan logout` 仍只在带 `--revoke` 时发送吊销。

### 4.7 CLI commands / 命令行

| Command / 命令 | Behavior / 行为 |
|---|---|
| `susan login` (`signin`) | If already signed in and `--force` is absent, print `Already signed in: <name> (<email>)` and return. Otherwise start the local device flow, refuse to open a verification URL whose host is not allowed (section 4.8), open `verification_uri_complete` in a browser, and print `Please complete authorization in your browser:`, the URL, `Verification code: <user_code> (valid for 15 minutes)`, `If the browser did not open, visit the address above manually.`, and `Waiting for authorization... (Ctrl+C to cancel)`. The "15 minutes" text is fixed; it does not read `expires_in`. / 已登录且没有 `--force` 时，打印 `Already signed in: <name> (<email>)` 并返回。否则启动本地设备流程；验证 URL 的主机不在允许列表时拒绝打开（第 4.8 节）；用浏览器打开 `verification_uri_complete`，并打印 `Please complete authorization in your browser:`、URL、`Verification code: <user_code> (valid for 15 minutes)`、`If the browser did not open, visit the address above manually.` 和 `Waiting for authorization... (Ctrl+C to cancel)`。“15 minutes” 是固定文字，不读取 `expires_in`。 |
| `--force` | Start a new flow even if already signed in. / 即使已登录也开始新流程。 |
| Authorized / 已授权 | `Signed in successfully: <name> (<email>)`. / `Signed in successfully: <name> (<email>)`。 |
| Denied / 拒绝 | `authorization was denied`. |
| Expired / 过期 | `the verification code has expired; please run `susan login` again. If this device was previously signed in to another account, remove it from that account's devices page first` |
| `susan logout` (`signout`) | `Signed out. Local credentials have been deleted.` Then, without `--revoke`: `To also disable this device on the Susan platform, remove it from your account's devices page.` / `Signed out. Local credentials have been deleted.` 没有 `--revoke` 时再打印 `To also disable this device on the Susan platform, remove it from your account's devices page.` |
| `--revoke` | Sends `{"revoke":true}`. The extra devices-page sentence is omitted. / 发送 `{"revoke":true}`。不再打印设备页那一句。 |
| Passive 401 during `run` / `run` 时遇到的 401 | `Open this link to sign in, then run the command again:` plus the URL. If the URL query has `user_code`, also print `Verification code: <code>`. The command does not wait. / 打印 `Open this link to sign in, then run the command again:` 和 URL。URL 查询里有 `user_code` 时再打印 `Verification code: <code>`。命令不等待。 |

If an upstream cloud 401 body already contains `signin_url`, the daemon forwards that body unchanged. The Susan platform's 401 has no `signin_url`, so the daemon starts the device flow and adds one. That helper is for cloud inference 401, not for `POST /api/me`.

上游云端 401 正文里已经有 `signin_url` 时，daemon 原样转发。Susan 平台的 401 没有 `signin_url`，所以 daemon 启动设备流程并补上。这个辅助逻辑用于云端推理 401，不用于 `POST /api/me`。

### 4.8 Verification URL allowlist / 验证 URL 白名单

Status: **in this repo**.

状态：**本仓库**。

`platform.ValidateVerificationURL` accepts only `http` or `https`. The host must be `localhost`, `127.0.0.1`, the hostname of `CloudHost()`, or the hostname of `SUSAN_DOT_COM_URL` (default `www.hisusan.cn`). The daemon rejects a platform Device Flow response whose `verification_uri` or `verification_uri_complete` fails this check. CLI `susan login`, the passive `run` 401 helper, and the desktop app refuse to open a disallowed URL.

`platform.ValidateVerificationURL` 只接受 `http` 或 `https`。主机必须是 `localhost`、`127.0.0.1`、`CloudHost()` 的主机名，或 `SUSAN_DOT_COM_URL` 的主机名（默认 `www.hisusan.cn`）。平台 Device Flow 响应里的 `verification_uri` 或 `verification_uri_complete` 未通过这项检查时，daemon 拒绝该响应。命令行 `susan login`、`run` 遇到的被动 401 辅助逻辑，以及桌面应用，都拒绝打开不被允许的 URL。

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
| HTTP 402, or the error text contains `402` | `payment_required` | Desktop: existing upgrade bar. CLI: the platform message, then a blank line, `You've reached your usage limit, please upgrade to continue:`, then the URL. Pro (`PlanSatisfies` true) uses `{SUSAN_DOT_COM}/account/billing`. Every other plan, including empty, uses `{SUSAN_DOT_COM}/pricing`. Default origin is `https://www.hisusan.cn`. / 桌面：现有升级条。命令行：平台原文，空行，`You've reached your usage limit, please upgrade to continue:`，然后是 URL。Pro（`PlanSatisfies` 为真）用 `{SUSAN_DOT_COM}/account/billing`。其他套餐包括空套餐用 `{SUSAN_DOT_COM}/pricing`。默认源是 `https://www.hisusan.cn`。 |
| HTTP 403 or the text contains `403`, and the text contains `susancloud`, and the text does not contain `is reserved` | `susancloud_forbidden` | Same upgrade UI. The URL is always `{SUSAN_DOT_COM}/pricing`. / 同一套升级界面。URL 固定是 `{SUSAN_DOT_COM}/pricing`。 |
| HTTP 429, a reserved-namespace push 403 (`namespace "..." is reserved`), cloud disabled, or any other error / HTTP 429、保留命名空间 push 的 403（`namespace "..." is reserved`）、云端关闭，或其他错误 | none | Platform or local message only. No upgrade link. / 只显示平台或本地原文。没有升级链接。 |

A string error such as `402 Payment Required` counts, even when it is not a typed HTTP status.

`402 Payment Required` 这种字符串错误也算，即使它不是带类型的 HTTP 状态。

### 5.3 Recommendations, tags, and cloud stubs / 推荐、标签与云端占位清单

| Behavior / 行为 | Detail / 细节 |
|---|---|
| Recommendation URL / 推荐地址 | `GET {CloudHost}/api/experimental/model-recommendations`, device-signed, timeout 3 seconds, refresh every 4 hours with 0.8–1.2 jitter. Failures back off through 5 minutes, 15 minutes, 1 hour, 4 hours. / `GET {CloudHost}/api/experimental/model-recommendations`，设备签名，超时 3 秒，每 4 小时刷新，抖动 0.8–1.2 倍。失败后退避依次为 5 分钟、15 分钟、1 小时、4 小时。 |
| HTTP 404 | Treated as "this host does not provide recommendations". Debug log only. The current list is kept. Failure count is not increased. / 视为“该主机不提供推荐”。只记调试日志。保留当前列表。不增加失败次数。 |
| Built-in fallback / 内置兜底 | Always drops names ending in `:cloud` or `-cloud`. After that filter the built-in list is `gemma4` and `qwen3.5`. The recommendation request goes to `CloudHost()`, default `https://www.hisusan.cn`, whether or not `SUSAN_CLOUD_HOST` is set. / 一律去掉以 `:cloud` 或 `-cloud` 结尾的名字。过滤后内置列表是 `gemma4` 和 `qwen3.5`。无论是否设置 `SUSAN_CLOUD_HOST`，推荐请求都发往 `CloudHost()`，默认 `https://www.hisusan.cn`。 |
| Returned cloud item / 返回的云端项 | A returned cloud item without `context_length` and `max_output_tokens` is dropped. Snapshot file is per host, section 3.3. / 返回的云端项若没有 `context_length` 和 `max_output_tokens` 会被丢掉。快照文件按主机分开，见第 3.3 节。 |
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

When a pull fails because the model's default tag does not exist in the registry — detected by the error string `pull model manifest: file does not exist` — `pullWithCloudSuggestion` in `cmd/cloud_suggest.go` checks whether a `:cloud` variant exists by calling `client.Show` on `<name>:cloud` (the show response is proxied to `CloudHost()`, so it answers "does a cloud version exist?"). Any show error means no suggestion. It only applies to default-tag names on the default registry (no explicit `:tag`, no `--insecure`, no existing `:cloud`/`:local` suffix, not a digest).

- Interactive TTY: prints `Did you mean "<name>:cloud"?` and asks for confirmation via `ConfirmPromptWithOptions`; on accept it pulls the `:cloud` name.
- Non-interactive (CI, script): returns the pull error augmented with `"<name>" is available as a cloud model. Try:\n  susan <verb> <name>:cloud` where `<verb>` is `run` or `pull`.

It is called from `showOrPullModel` (used by `susan run` and the interactive launcher) and directly from the `susan pull` command path in `cmd/cmd.go`.

当 pull 因为模型默认 tag 在仓库中不存在而失败时——通过错误文本 `pull model manifest: file does not exist` 判定——`cmd/cloud_suggest.go` 的 `pullWithCloudSuggestion` 会用 `client.Show` 探测 `<name>:cloud` 是否存在（show 请求被代理到 `CloudHost()`，所以能回答"是否有云端版本"）。任何 show 错误都表示不建议。只适用于默认仓库上的默认 tag 名字（无显式 `:tag`、无 `--insecure`、无已有的 `:cloud`/`:local` 后缀、不是 digest）。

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

### 5.8 Hisusan registry host / Hisusan 仓库主机

Status: **in this repo**. Default pull host is still `registry.ollama.ai`.

状态：**本仓库**。默认 pull 主机仍是 `registry.ollama.ai`。

`types/model/hisusan.go` recognizes host `registry.hisusan.cn` (port ignored, case-insensitive). A push whose model host is that name is refused before the reserved-namespace check:

- CLI `susan push`: error `Pushing to registry.hisusan.cn is in development. Please wait.`
- Daemon `POST /api/push`: HTTP 501 with the same `error` string.

`types/model/hisusan.go` 识别主机 `registry.hisusan.cn`（忽略端口，大小写不敏感）。模型主机是这个名字时，push 在保留命名空间检查之前就被拒绝：

- 命令行 `susan push`：错误 `Pushing to registry.hisusan.cn is in development. Please wait.`
- daemon `POST /api/push`：HTTP 501，同一段 `error` 文本。

CLI cloud-model detection in `cmd/cmd.go` still treats a model as cloud when `Show` returns `RemoteHost` with prefix `https://ollama.com`, or when the user typed an explicit `:cloud` suffix. A platform `RemoteHost` of `https://www.hisusan.cn` is not matched by that prefix check.

`cmd/cmd.go` 里命令行判断云端模型时，仍在 `Show` 返回的 `RemoteHost` 以 `https://ollama.com` 为前缀，或用户显式写了 `:cloud` 后缀时，把它当作云端。平台若返回 `RemoteHost` `https://www.hisusan.cn`，这条前缀检查匹配不到。

### 5.9 Desktop update check / 桌面更新检查

Status: **in this repo**. The server that answers it is a **client contract**.

状态：**本仓库**。应答它的服务端是**客户端契约**。

Windows and macOS desktop check `{CloudHost()}/api/update`. Query parameters: `os`, `arch`, `version`, `ts`; macOS also sends `id` when the store has a device id; a signed `nonce` is added when a key pair exists. `Authorization` is the same Ed25519 signature style as section 5.1. User-Agent is `susan/<version> <arch> Go/<goversion> <os>`. HTTP 204 means up to date. HTTP 200 JSON is `{"url":"...","version":"..."}`. The check runs 3 seconds after start, then every hour. Auto-download follows the desktop `AutoUpdateEnabled` setting. There is no `SUSAN_UPDATE_URL` override in the current updater.

Windows 和 macOS 桌面请求 `{CloudHost()}/api/update`。查询参数：`os`、`arch`、`version`、`ts`；macOS 在本地存有设备 id 时另带 `id`；已有密钥对时加上签名 `nonce`。`Authorization` 与第 5.1 节同一套 Ed25519 签名。User-Agent 是 `susan/<version> <arch> Go/<goversion> <os>`。HTTP 204 表示已是最新。HTTP 200 的 JSON 是 `{"url":"...","version":"..."}`。启动 3 秒后检查一次，之后每小时一次。是否自动下载跟桌面设置 `AutoUpdateEnabled`。当前更新器没有 `SUSAN_UPDATE_URL` 覆盖。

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

The kept Agent TUI source still contains skill loading and tools, even though the menu does not start it:

- Skill roots, lowest precedence first: `~/.agents/skills/`, the Susan user skills dir (`SUSAN_SKILLS` or `~/.susan/skills/`), `<project>/.agents/skills/`, `<project>/.susan/skills/`. A bundled `skill-creator` skill is installed into the user Susan skills dir.
- Tools registered by `cmd/agent_tui.go`: `bash` on Unix, `powershell` on Windows, plus `read`, `edit`, `skill`, `web_search`, and `web_fetch`. `SUSAN_AGENT_DISABLE_SHELL` and `SUSAN_AGENT_DISABLE_WEBSEARCH` turn the matching tools off.
- Default `susan run` and the interactive model chat do not register those tools. A model tool call is printed as `Model called a non-existent function`.

**中文**

Ollama 提交 `c2b7368d` 已经删除这套界面。今天的 Susan 仍保留源码，但没有调用。从该提交重做时，必须从当前 Susan 仓库复制这些目录和文件：

- `agent/`
- `cmd/agent_tui.go`
- `cmd/tui/chat/`
- `cmd/internal/filedata/`

交互式模型菜单调用 `launchInteractiveModel`。它不调用 `GenerateAgentTUI`。保持这个调用不接上。

保留的 Agent TUI 源码里仍有 skills 加载和工具，只是菜单不会启动它：

- Skills 根目录，优先级从低到高：`~/.agents/skills/`、Susan 用户 skills 目录（`SUSAN_SKILLS` 或 `~/.susan/skills/`）、`<project>/.agents/skills/`、`<project>/.susan/skills/`。内置 `skill-creator` skill 会装进用户 Susan skills 目录。
- `cmd/agent_tui.go` 注册的工具：Unix 上是 `bash`，Windows 上是 `powershell`，另外还有 `read`、`edit`、`skill`、`web_search`、`web_fetch`。`SUSAN_AGENT_DISABLE_SHELL` 和 `SUSAN_AGENT_DISABLE_WEBSEARCH` 会关掉对应工具。
- 默认的 `susan run` 和交互式模型对话不注册这些工具。模型若发起工具调用，会打印 `Model called a non-existent function`。

### 6.4 Desktop UI / 桌面界面

Status: **in this repo**. Windows and macOS.

状态：**本仓库**。Windows 和 macOS。

The desktop UI is a local web app served by the desktop process. It talks to the daemon through that process. Routes:

桌面 UI 是桌面进程提供的本地网页应用。它通过该进程访问 daemon。路由：

| Route / 路由 | What the user sees / 用户看到的 |
|---|---|
| `/onboarding` | First-run wizard. Intro title `Welcome to Susan!` with image `/hello.png`. Features: `Connect your apps`, `Easily switch models`, `Your data stays yours`. Then `Create an account` (device flow) or `No thanks, I'll use Susan locally`. Last step copies the command `susan`. Completing it sets onboarding version 1 and opens Apps. `/onboarding?preview=1` skips the auto-redirect. / 首次引导。介绍页标题 `Welcome to Susan!`，图片 `/hello.png`。功能点：`Connect your apps`、`Easily switch models`、`Your data stays yours`。然后是 `Create an account`（设备登录）或 `No thanks, I'll use Susan locally`。最后一步复制命令 `susan`。完成后写入引导版本 1 并打开 Apps。`/onboarding?preview=1` 跳过自动跳转。 |
| `/` and `/c/$chatId` | Main chat. Empty home uses chat id `new`. Sidebar groups chats as Today / This week / Older, with rename and delete. / 主对话。空首页的 chat id 是 `new`。侧栏把对话分成 Today / This week / Older，可重命名和删除。 |
| `/connect` | Apps panel. Windows cards copy `susan launch <id>`. macOS also shows Claude Code and ChatGPT connect rows. / Apps 面板。Windows 卡片复制 `susan launch <id>`。macOS 另显示 Claude Code 和 ChatGPT 连接行。 |
| `/settings` | Account, cloud toggle, auto-update, expose to network, model directory, context length, Claude/ChatGPT model maps on non-Windows, reset to defaults. / 账号、云开关、自动更新、对外暴露、模型目录、上下文长度、非 Windows 上的 Claude/ChatGPT 模型映射、恢复默认。 |

Chat features in this repo:

本仓库里的对话能力：

- Model picker merges local `/api/tags` with recommendation `:cloud` entries (section 5.6). Cloud models are hidden when cloud is off.
- Web search toggle appears when the model has tools capability and cloud is on. The desktop process then runs a tool loop: `web_search` / `web_fetch` for ordinary models, or `browser.search` / `browser.open` / `browser.find` when the model name starts with `gpt-oss`. Those browser tools fetch and crawl; they do not drive a real OS browser.
- Thinking toggle; gpt-oss uses Low / Medium / High. File upload default max is 10 MB. Citations, streaming, cancel, download progress, and a stale-model Update prompt are present.
- Unsigned cloud chat shows `Cloud models require a Susan account`. Unsigned web search shows `Web search requires a Susan account`. Usage-limit errors show the upgrade bar in section 5.2.
- Settings Sign in uses Device Flow. Signed-in Settings shows Upgrade to `/account/upgradeplan` for a free plan, Manage to `/account/usage`, and Sign out with `revoke: true`.

- 模型选择器把本地 `/api/tags` 与推荐里的 `:cloud` 项合并（第 5.6 节）。云关闭时隐藏云端模型。
- 模型具备 tools 能力且云开启时出现网页搜索开关。随后桌面进程跑工具循环：普通模型用 `web_search` / `web_fetch`；模型名以 `gpt-oss` 开头时用 `browser.search` / `browser.open` / `browser.find`。这些 browser 工具做的是抓取和爬取，不驱动真实操作系统浏览器。
- 思考开关；gpt-oss 使用 Low / Medium / High。文件上传默认上限 10 MB。引用、流式输出、取消、下载进度，以及模型有新版本时的 Update 提示都在。
- 未登录使用云端对话时显示 `Cloud models require a Susan account`。未登录使用网页搜索时显示 `Web search requires a Susan account`。额度错误显示第 5.2 节的升级条。
- 设置页 Sign in 走 Device Flow。已登录时，免费套餐显示 Upgrade 到 `/account/upgradeplan`，Manage 到 `/account/usage`，Sign out 带 `revoke: true`。

When `window.SUSAN_TOOLS` is true, Settings also shows Enable Agent Mode and Enable Tools Mode. Those switches are stored. The current chat tool loop keys off the request `web_search` flag, not those switches.

`window.SUSAN_TOOLS` 为真时，设置页还会显示 Enable Agent Mode 和 Enable Tools Mode。这两个开关会存下来。当前对话工具循环看的是请求里的 `web_search`，不是这两个开关。

Windows tray menu: `Open Susan`, `Settings`, `Sign in to Susan Cloud…` or `Signed in: <name>` plus `Sign out`, `View logs`, update items `An update is available` / `Restart to update`, `Quit Susan`. macOS menu bar: `Open Susan`, `Settings`, update items, `Quit Susan`, and optional Claude / ChatGPT rows when "show apps in menu" is on.

Windows 托盘菜单：`Open Susan`、`Settings`、`Sign in to Susan Cloud…` 或 `Signed in: <name>` 加 `Sign out`、`View logs`、更新项 `An update is available` / `Restart to update`、`Quit Susan`。macOS 菜单栏：`Open Susan`、`Settings`、更新项、`Quit Susan`；打开“在菜单中显示应用”时还有 Claude / ChatGPT 行。

Desktop UI local API, served by `app/ui/ui.go`, not by the daemon:

桌面 UI 本地 API，由 `app/ui/ui.go` 提供，不是 daemon：

`GET /api/v1/chats`, `GET`/`POST`/`DELETE /api/v1/chat/{id}`, `POST /api/v1/create-chat`, `PUT /api/v1/chat/{id}/rename`, `GET /api/v1/inference-compute`, `POST /api/v1/model/upstream`, `GET`/`POST /api/v1/settings`, `GET`/`POST /api/v1/cloud`, `GET /api/v1/models/cloud`, `GET /api/v1/integrations`, `GET /api/v1/integrations/{integration}/models`. The UI process also reverse-proxies selected daemon routes, including account routes behind the checks in section 4.2.2.

以上路由由桌面 UI 进程提供。UI 进程还会反向代理部分 daemon 路由，其中账号路由要经过第 4.2.2 节的检查。

### 6.5 CLI welcome, auto-start, and launch integrations / 命令行欢迎页、自动拉起与启动集成

Status: **in this repo**.

状态：**本仓库**。

Bare `susan` on a TTY runs the welcome TUI when onboarding is incomplete, then the interactive launcher menu. The menu can run a model through `launchInteractiveModel` or launch an integration. `susan launch` with no integration name opens the same menu. Flags that require an integration name: `--model`, `--config`, `--restore`, `-y` / `--yes`. Extra args after `--` are passed to the integration.

终端里的裸 `susan` 在引导未完成时先跑欢迎 TUI，再进入交互启动菜单。菜单可以通过 `launchInteractiveModel` 跑模型，或启动一个集成。不带集成名的 `susan launch` 打开同一菜单。必须带集成名的旗标：`--model`、`--config`、`--restore`、`-y` / `--yes`。`--` 之后的额外参数传给该集成。

On Windows and macOS, a CLI command that cannot reach the daemon starts the desktop app (`susan app.exe` on Windows). On Linux the CLI tells the user to run `susan serve`. Hidden commands: `runner`, `gpu-discover`.

在 Windows 和 macOS 上，命令行连不上 daemon 时会拉起桌面应用（Windows 上是 `susan app.exe`）。Linux 上命令行提示用户运行 `susan serve`。隐藏命令：`runner`、`gpu-discover`。

Current `susan launch` registry, beyond the five names in section 7:

当前 `susan launch` 注册表，超出第 7 节那五个名字的部分：

| Name / 名字 | Aliases / 别名 | Menu / 菜单 |
|---|---|---|
| `claude` | | visible / 可见 |
| `chatgpt` | `codex-app`, `codex-desktop`, `codex-gui` | visible / 可见 |
| `claude-desktop` | `claude-app` | hidden; CLI `--restore` only / 隐藏；命令行只能 `--restore` |
| `cline` | | visible / 可见 |
| `codex` | | visible / 可见 |
| `kimi` | | hidden / 隐藏 |
| `muse` | `muse-code` | hidden / 隐藏 |
| `copilot` | `copilot-cli` | visible / 可见 |
| `droid` | | visible / 可见 |
| `dsh` | `deepseek-harness` | visible / 可见 |
| `opencode` | | visible / 可见 |
| `omp` | | visible / 可见 |
| `openclaw` | `clawdbot`, `moltbot` | visible / 可见 |
| `pi` | | visible / 可见 |
| `pool` | | visible; omitted on Windows / 可见；Windows 上不列出 |
| `hermes` | | visible / 可见 |
| `hermes-desktop` | | visible / 可见 |
| `vscode` | `code` | hidden / 隐藏 |
| `qwen` | | visible / 可见 |

Visible menu order: `claude`, `chatgpt`, `hermes`, `openclaw`, `opencode`, `hermes-desktop`, `codex`, `copilot`, `omp`, `cline`, `droid`, `dsh`, `pi`, `pool`, `qwen`. `susan launch --help` still says that bare launch is equivalent to running `ollama` directly.

可见菜单顺序：`claude`、`chatgpt`、`hermes`、`openclaw`、`opencode`、`hermes-desktop`、`codex`、`copilot`、`omp`、`cline`、`droid`、`dsh`、`pi`、`pool`、`qwen`。`susan launch --help` 仍写着裸启动相当于直接运行 `ollama`。

## 7. Inherited Ollama engine / 继承的 Ollama 引擎

**English**

This comes from commit `c2b7368d`. It is not Susan-authored. Use that commit's source rather than this list.

- Local model library: pull, list, show, run, create, copy, delete, and the push protocol.
- Local inference through llama.cpp and MLX. Build-time GPU backends: `cuda_v12`, `cuda_v13`, `rocm_v7_1`, `rocm_v7_2`, `vulkan`, JetPack. macOS arm64 builds Metal by default.
- CLI chat (`susan` with no arguments, and `susan run`). The current tree also has the welcome TUI and launcher menu in section 6.5.
- Desktop chat window on Windows and macOS. Current screens, tray, and UI API are in section 6.4.
- OpenAI-compatible HTTP API on the local daemon, plus Ollama's native `/api/*` routes. The current tree also registers `POST /v1/responses`, `POST /v1/responses/compact`, `POST /v1/messages`, `POST /v1/audio/transcriptions`, `POST /v1/systemone`, `POST /api/embed`, and `POST /api/embeddings`.
- `susan launch` integrations present at that commit, including Claude Code, Codex, Copilot CLI, OpenCode, and OpenClaw. Their Ollama API-key setting is renamed as in section 3.2. The current registry is listed in section 6.5.
- The `:cloud` proxy shape. Susan points it at section 5.

**中文**

这些来自提交 `c2b7368d`。不是 Susan 编写的。用那次提交的源码，不要用这份名单重写。

- 本地模型库：pull、list、show、run、create、copy、delete，以及 push 协议。
- 通过 llama.cpp 和 MLX 做本地推理。构建期 GPU 后端：`cuda_v12`、`cuda_v13`、`rocm_v7_1`、`rocm_v7_2`、`vulkan`、JetPack。macOS arm64 默认构建 Metal。
- 命令行对话（不带参数的 `susan`，以及 `susan run`）。当前代码树还有第 6.5 节的欢迎 TUI 和启动菜单。
- Windows 和 macOS 上的桌面对话窗口。当前页面、托盘和 UI API 见第 6.4 节。
- 本地 daemon 上的 OpenAI 兼容 HTTP API，以及 Ollama 原生的 `/api/*` 路由。当前代码树还注册了 `POST /v1/responses`、`POST /v1/responses/compact`、`POST /v1/messages`、`POST /v1/audio/transcriptions`、`POST /v1/systemone`、`POST /api/embed`、`POST /api/embeddings`。
- 该提交里已有的 `susan launch` 集成，包括 Claude Code、Codex、Copilot CLI、OpenCode 和 OpenClaw。它们的 Ollama API key 设置按第 3.2 节改名。当前注册表见第 6.5 节。
- `:cloud` 代理形态。Susan 按第 5 节接到自己的主机。

**Critical reminder for re-builders** — 给重做者的关键提醒：

You cannot use commit `c2b7368d`'s `server/routes.go` directly. Susan wraps the upstream inference routes with two middlewares defined in `server/cloud_proxy.go`:

- `cloudPassthroughMiddleware` — wraps `/api/generate`, `/api/chat`, `/v1/chat/completions`, `/v1/completions`, `/v1/embeddings`, `/v1/responses`, and `/v1/messages`. When the parsed model ref's source is cloud (§3.4), the middleware transparently forwards the request to `CloudHost()` with device signatures (§5.1), and never calls Ollama's local inference handler.
- `cloudModelPathPassthroughMiddleware` — wraps `/v1/models/:model` and similar single-model endpoints to route `foo:cloud` refs to the cloud host.

Additionally, `server/create.go` handles `:cloud` refs in two places (~line 223 and ~line 969), neither of which is a plain rejection:

- `FROM <model>:cloud` is not rejected — it is converted into a remote create: `remoteHost` defaults to `cloudTargetURL()` and the request is delegated to the remote (cloud) server API. So `susan create` can wrap a cloud model as a base layer via the platform, but the model is not imported into the local store as a `:cloud` ref.
- Manifest-list entries (`r.List`) that resolve to `:cloud` are rejected with `manifest list entries must be local models` (~line 969).

Both behaviors are Susan additions absent from `c2b7368d`. If you re-copy `c2b7368d`'s `server/create.go` verbatim you lose the cloud-source handling entirely.

你不能直接使用提交 `c2b7368d` 的 `server/routes.go`。Susan 在 `server/cloud_proxy.go` 里给上游推理路由包了两层中间件：
- `cloudPassthroughMiddleware` — 包 `/api/generate`、`/api/chat`、`/v1/chat/completions`、`/v1/completions`、`/v1/embeddings`、`/v1/responses`、`/v1/messages`。当解析后的模型 ref 来源是 cloud（§3.4）时，中间件直接用设备签名代理到 `CloudHost()`（§5.1），完全不走 Ollama 的本地推理 handler。
- `cloudModelPathPassthroughMiddleware` — 包 `/v1/models/:model` 等单模型端点，把 `foo:cloud` ref 路由到云端。

另外 `server/create.go` 在两处（约行 223、行 969）处理 `:cloud` ref，都不是简单拒绝：

- `FROM <model>:cloud` 不会被拒绝——它会被转成远程创建：`remoteHost` 默认为 `cloudTargetURL()`，请求委托给远程（云端）服务端 API。所以 `susan create` 可以通过平台把云端模型作为 base layer 包装进来，但模型不会以 `:cloud` ref 形式导入本地库。
- manifest 列表条目（`r.List`）解析为 `:cloud` 时被拒绝，报 `manifest list entries must be local models`（约行 969）。

这两处都是 `c2b7368d` 里没有的 Susan 新增。如果直接拷贝 `c2b7368d` 的 `server/create.go`，云端来源处理就整体丢失。

## 8. Ollama changes not yet pulled / 尚未拉取的 Ollama 变更

**English**

These landed after `c2b7368d`. The 2 December 2026 comparison treated the whole table as absent. As of 24 December 2026 this tree already contains some later surfaces: `POST /v1/systemone` with package `decision/`, `POST /v1/audio/transcriptions`, and `susan launch kimi`. macOS speech (`phonon`, `/v1/audio/speech`) is still absent. Do not add a remaining absent item when matching today's Susan.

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

这些变更在 `c2b7368d` 之后进入 Ollama。2026 年 12 月 2 日的对照把整张表都当成尚未拉取。截至 2026 年 12 月 24 日，本代码树已经有其中一部分：带 `decision/` 包的 `POST /v1/systemone`、`POST /v1/audio/transcriptions`，以及 `susan launch kimi`。macOS 语音（`phonon`、`/v1/audio/speech`）仍然没有。要和今天的 Susan 一致，就不要把表里仍缺失的项加进来。

## 9. Client work that is not implemented / 客户端里还没有的工作

**English**

These are easy to add by mistake. Today's client does not do them.

| Item / 项 | What exists today / 今天的实际情况 |
|---|---|
| Daemon reads `SUSAN_API_KEY` and calls the platform with `Bearer sk-susan-...` / daemon 读取 `SUSAN_API_KEY`，用 `Bearer sk-susan-...` 调用平台 | Not implemented. `SUSAN_API_KEY` is only the renamed variable in section 3.2. Local `:cloud` uses the device signature in section 5.1. / 没有实现。`SUSAN_API_KEY` 只是第 3.2 节那个改名变量。本地 `:cloud` 使用第 5.1 节的设备签名。 |
| `registry.susan.com` as the default pull host / 把 `registry.susan.com` 当作默认 pull 主机 | Not implemented. Pull uses `registry.ollama.ai`. / 没有实现。pull 使用 `registry.ollama.ai`。 |
| Opening user push to a Susan registry / 向 Susan 仓库开放用户 push | The push protocol and the reserved-namespace check exist. The default registry is still Ollama's. Push to `registry.hisusan.cn` is recognized and refused with the developing message in section 5.8. / push 协议和保留命名空间检查已经存在。默认仓库仍是 Ollama 的。向 `registry.hisusan.cn` 的 push 会被识别，并以第 5.8 节的开发中文案拒绝。 |
| Treating `~/.susan/daemon.token` as a platform credential / 把 `~/.susan/daemon.token` 当作平台凭据 | Not a platform credential. It only authenticates local callers of the daemon account routes in section 4.2.2. / 不是平台凭据。它只认证第 4.2.2 节里 daemon 账号路由的本地调用方。 |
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
- `auth/platform/credentials_windows.go` / `credentials_other.go` — Windows DACL vs POSIX `0600` for `auth.json`.
- `auth/platform/daemon_token.go`, `server/account_auth.go`, `api/client.go` `attachDaemonToken`, `app/ui/ui.go` `injectDaemonAccountAuth` — local daemon token (§4.2.2).
- `auth/platform/verify_url.go` — Device Flow verification URL allowlist (§4.8).
- `auth/platform/privatefs.go` — `~/.susan` directory and credential file hardening.
- `api/client.go` — `ClientKindHeader` constant for `X-Susan-Client`.
- `app/cmd/app/app_windows.go` `registerSusanURLScheme`, `app/cmd/app/app.go` `parseURLScheme`, `app/ollama.iss` — `susan://` scheme registration (§3.6).
- `app/server/server.go`, `app/ui/app/src/hooks/useHealth.ts` — server lookup and health poll.
- `app/ui/ui.go`, `app/ui/app/src/` — desktop UI routes, chat tools, settings, Apps (§6.4).
- `app/wintray/` — Windows tray menu (§6.4).
- `cmd/launch/registry.go`, `cmd/welcome.go`, `cmd/start_windows.go`, `cmd/start_darwin.go` — launch registry, welcome TUI, CLI auto-start (§6.5).
- `types/model/hisusan.go` — `registry.hisusan.cn` push refusal (§5.8).
- `app/store/store.go`, `internal/onboarding/`, `app/updater/` — data, onboarding marker, and update check (§5.9).
- `agent/skills.go` — skill roots kept with the unwired Agent TUI (§6.3).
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
- `auth/platform/credentials_windows.go` / `credentials_other.go`：Windows DACL 与 POSIX `0600` 两套 `auth.json` 权限实现。
- `auth/platform/daemon_token.go`、`server/account_auth.go`、`api/client.go` 的 `attachDaemonToken`、`app/ui/ui.go` 的 `injectDaemonAccountAuth`：本地 daemon token（§4.2.2）。
- `auth/platform/verify_url.go`：Device Flow 验证 URL 白名单（§4.8）。
- `auth/platform/privatefs.go`：`~/.susan` 目录和凭据文件加固。
- `api/client.go`：`X-Susan-Client` 头名常量 `ClientKindHeader`。
- `app/cmd/app/app_windows.go` 的 `registerSusanURLScheme`、`app/cmd/app/app.go` 的 `parseURLScheme`、`app/ollama.iss`：`susan://` 协议注册（§3.6）。
- `app/server/server.go`、`app/ui/app/src/hooks/useHealth.ts`：服务查找和健康轮询。
- `app/ui/ui.go`、`app/ui/app/src/`：桌面 UI 路由、对话工具、设置、Apps（§6.4）。
- `app/wintray/`：Windows 托盘菜单（§6.4）。
- `cmd/launch/registry.go`、`cmd/welcome.go`、`cmd/start_windows.go`、`cmd/start_darwin.go`：启动注册表、欢迎 TUI、命令行自动拉起（§6.5）。
- `types/model/hisusan.go`：拒绝向 `registry.hisusan.cn` push（§5.8）。
- `app/store/store.go`、`internal/onboarding/`、`app/updater/`：数据、引导完成标记和更新检查（§5.9）。
- `agent/skills.go`：随未接线 Agent TUI 保留的 skills 根目录（§6.3）。
- `product/recordUpstreamMerge.txt`：Agent/TUI 保留但不调用。
- Git：`275be9a2` 合并了上游 `c2b7368d`。

第 8 节的 Ollama 发行说明：`github.com/ollama/ollama` 上的标签 `v0.40.11` 至 `v0.40.19`，以及 `v0.40.20-rc0` 的 workflow 记录。
