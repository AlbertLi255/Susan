# Susan sandbox 功能扫描报告

- 日期：2026-12-23
- 范围：本机 sandbox，`127.0.0.1:14343`、`localhost:8000`、`localhost:3000`；12-24 Desktop 补测使用隔离 daemon `127.0.0.1:14344`
- 测试人：AI 辅助扫描
- 结论：**部分通过**。本地引擎、模型管理、CLI、平台网页主路径可用；云端推理、网页 Chat、web search/fetch 在当前 sandbox 不可用。12-24 补测：Desktop 窗口启动失败，托盘可用并能发起登录，授权及登出待验证。
- 本报告不记录用户码、设备码、令牌、私钥、邮箱、用户名或数据库口令

---

## 一、环境

| 项 | 值 |
|---|---|
| Desktop 分支 | `feature/new_desktop_fixSusanAfterAlignment_01` @ `b9ae954a` |
| Platform 分支 | `feature/web_fixSusanAfterAlignment_01` @ `79956ea` |
| 平台 API | 扫描开始时已在 `127.0.0.1:8000` 运行，`GET /` 返回 running |
| 平台 Web | 扫描开始时已在 `localhost:3000` 运行 |
| Desktop daemon | 开始时未运行。本次用当前源码 `go build` 后启动 `susan.exe serve`，`SUSAN_CLOUD_HOST=http://localhost:8000`，`SUSAN_MODELS=D:\softwares\susan\models` |
| 本地模型库 | `qwen3.5:4b`、`gemma4:12b` |
| 本机 daemon 登录态 | `~/.susan/auth.json` 不存在。带本地 token 的 `POST /api/me` 返回 401 |
| 平台网页登录态 | 浏览器已有会话，账户页可打开 |
| 原生推理程序 | 开始时仓库内没有 `llama-server`。本次编译 CPU 版并放到 `build/lib/ollama` 后，本地推理恢复 |
| Desktop UI | 12-23 未启动；12-24 用当前源码构建原生 Windows Desktop，未使用 Vite，见第九节 |

扫描开始时 `GET /api/generate` 返回 500，原因是找不到 `llama-server`。补齐原生程序并重启 daemon 后，同一接口返回 200。

---

## 二、自动化测试

### Desktop

```
go test ./auth/platform ./api ./cmd ./app/ui ./internal/modelref ./server -count=1
  ok  auth/platform
  ok  api
  ok  cmd
  ok  app/ui
  ok  internal/modelref
  FAIL server   5 项失败，见下表

npx vitest run
  Test Files  23 passed
  Tests       233 passed
```

`./server` 失败项与 2026-12-23 的 0025 复测记录一致，本次未改代码：

| 用例 | 现象 |
|---|---|
| `TestSigninDeviceRequiresCloudHost` | 期望 400，实际 502；临时目录没有设备密钥 |
| `TestCloudTargetFollowsCloudHost` | 默认 cloudTarget 为 `https://www.hisusan.cn`，用例仍期望 `https://ollama.com` |
| `TestModelRecommendationsCacheRefreshAppliesServerSideChanges` | 推荐 URL 使用 `www.hisusan.cn`，用例仍期望 `ollama.com` |
| `TestModelRecommendationsHandlerReturnsDefaults` | 默认推荐列表为 `[gemma4 qwen3.5]`，用例仍期望旧 cloud 列表 |
| `TestCreateFromCloudSourceSuffix` | remote host 为 `https://www.hisusan.cn:443`，用例仍期望 `https://ollama.com:443` |

### Platform

```
pytest app/tests/test_device_flow.py app/tests/test_web_session.py app/tests/test_startup.py app/tests/test_migrations.py
  52 passed

pytest app/tests/test_billing.py app/tests/test_web_chat.py app/tests/test_library.py app/tests/test_native_api.py app/tests/test_compat.py app/tests/test_user_password.py app/tests/test_security.py
  109 passed, 1 skipped
```

---

## 三、本地 daemon / CLI

| 检查项 | 结果 | 证据 |
|---|---|---|
| 只监听 `127.0.0.1:14343` | 通过 | `Get-NetTCPConnection` 仅 loopback |
| `GET /` | 通过 | 200 `Susan is running` |
| `GET /api/version` | 通过 | 200，version `0.0.0` |
| `GET /api/status` | 通过 | cloud disabled=false |
| `GET /api/tags`、`susan list` | 通过 | 列出 `qwen3.5:4b`、`gemma4:12b` |
| `POST /api/show` 本地模型 | 通过 | 200 |
| `GET /api/ps`、`susan ps` | 通过 | 推理前为空；加载后可见 `qwen3.5:4b` |
| `POST /api/copy` 再 `DELETE` | 通过 | copy 200，delete 200，tags 恢复为原来两个模型 |
| 保留命名空间 push | 通过 | `susan/test` → 403 |
| 缺失 blob HEAD | 通过 | 404，路由存在 |
| Host `evil.example` | 通过 | 403 |
| Origin `https://evil.example` | 通过 | 403 |
| Origin `http://localhost:9999` 读 `/api/tags` | 通过 | 200，且带对应 ACAO |
| 五个账号 API 无 token | 通过 | 全部 401；`POST /api/me` body 仅为 `{"error":"unauthorized"}` |
| Origin `http://localhost:9999` 读 `/api/me` | 通过 | 401，无 ACAO |
| 本地 generate / chat / v1 chat | 通过（补齐 llama-server 后） | `think=false` 时 generate 返回 `pong`；`susan run` 同样打出 `pong` |
| 本地 embed | 路由在 | 501，当前 runner 未以 embeddings 模式启动 |
| `/v1/models`、`/v1/models/qwen3.5:4b` | 通过 | 200 |
| 推荐列表 | 部分通过 | daemon 返回本地兜底 `gemma4`、`qwen3.5`。平台因未配置 Runtime 返回空推荐，daemon 记 `empty recommendations` |

补齐前的失败证据：`POST /api/generate|chat` 与 `/v1/chat/completions` 均为 500，正文为 `llama-server binary not found`。补齐后 daemon 日志出现 `starting llama-server` 与 `llama-server started in 45.81 seconds`。

---

## 四、登录、云端与实验接口

| 检查项 | 结果 | 证据 |
|---|---|---|
| daemon Device Flow 状态 | 未登录 | 带 token 的 status 为 `idle`；`auth.json` 不存在 |
| 完整 Device Flow 浏览器授权 | 未完成 | 12-24 隔离补测已从托盘发起 Device Flow；未确认授权成功，见第九节 |
| 云端 `show` / `generate` | 失败 | 502 `Inference runtime unavailable / 推理服务暂不可用，请稍后重试` |
| 平台 `/api/tags`、`/api/balance`、推荐 | 需鉴权 | 无签名请求 401 |
| `POST /api/experimental/web_search` | 失败 | daemon 404，正文 `{"detail":"Not Found"}` |
| `POST /api/experimental/web_fetch` | 失败 | 同上 |
| 平台 `POST /api/web_search` | 失败 | 404。平台代码中无 web_search / web_fetch 路由 |

云端失败与平台配置一致：`cloud_runtime_host` 为空时，推荐接口直接返回空列表，推理返回 Runtime 不可用。

---

## 五、平台网页

| 页面 | 结果 | 证据 |
|---|---|---|
| `/` | 通过 | 首页可开，导航含 Chat / Model Hub / Docs / Pricing / Download |
| `/pricing` | 通过 | Free / Pro / Plus / Team / Enterprise 与充值档可见 |
| `/library` | 通过 | Model Hub 可搜索，Featured / Latest 有模型卡片 |
| `/docs` | 通过 | 文档首页可开，含本机 `127.0.0.1:14343` 说明 |
| `/download` | 通过 | Windows / macOS / Linux 下载入口可见 |
| `/signin` | 通过 | 登录表单可见 |
| `/device` | 未登录会跳转 | HTTP 307 |
| `/chat` | 未开放 | 页面写明「产品暂未上线 / Web Chat is not available yet」 |
| `/account/profile` | 通过 | 已登录会话可打开资料页 |
| `/account/billing` | 通过 | 显示余额、Free 档、订阅与充值入口；本地为模拟支付说明 |
| `/account/usage` | 通过 | 本月请求与 token 为 0。页脚仍写 “Billing, pricing and invoices are coming in B5.”，与已上线的 billing/pricing 不一致 |
| `/account/devices` | 通过 | 当前无已绑定设备 |
| `/account/security` | 通过 | 已有改密码表单和删除账户区，不再是 Coming Soon |
| `/account/agents` | 占位 | Coming Soon，对应 backlog 0021-s3 |
| `/account/skills` | 占位 | Coming Soon，对应 backlog 0021-s2 |

账户页首次打开会先显示 Loading，随后进入已登录内容。

---

## 六、已知产品项对照

| 项 | 本次观察 |
|---|---|
| 0025 Device Flow 安全 | 账号 API 无 token 仍 401；任意 localhost Origin 不能读 `/api/me`。完整 13 项见当日 0025 报告 |
| 0027 升级入口 | 当前代码里 `DefaultUpgradeURL` 已指向 `/pricing`，`DefaultBillingURL` 指向 `/account/billing`；Desktop Chat 按套餐选择这两个地址。backlog 仍标未完成。本次未做 402/403 实跳 |
| 0028 云端模型识别 | `cmd/cmd.go` 仍用 `strings.HasPrefix(info.RemoteHost, "https://ollama.com")`。本次云端 show 已 502，未能用 hisusan RemoteHost 清单做 live 验证 |
| 0021-s2 / 0021-s3 | Skills、Agents 仍为 Coming Soon |
| Desktop UI | 12-24 已实测窗口启动和托盘登录入口；聊天及设置页仍未验收，见第九节 |

---

## 七、未纳入 / 残留风险

1. 12-24 Desktop 窗口启动失败；托盘 Sign in 已实测到发起请求，未验证授权完成或 Sign out。
2. 12-23 原 daemon 不用于补测登录；12-24 隔离 daemon 未检测到测试会话凭据。
3. 未 pull 新模型，未做 GPU 推理。本机 GPU discovery 走 CPU。
4. 未扫描 `www.hisusan.cn`。
5. 未改 backlog 状态，未 git commit/push。
6. 为完成本地推理扫描，编译了 CPU `llama-server` 并复制到 `build/lib/ollama`。这是本机运行依赖，不是产品代码修改。
7. 平台网页 Chat 自动化测试通过，但 live `/chat` 仍显示未上线。

---

## 八、总体判定

**本地 Susan 主路径可用，云端与部分平台能力在当前 sandbox 不可用。**

已证实可用：daemon 存活与 loopback 绑定、模型列表/show/copy/delete、保留命名空间、账号 API 本地鉴权、补齐 `llama-server` 后的本地 generate/chat/CLI run、平台首页/定价/模型库/文档/下载、已登录账户资料/计费/用量/设备/安全页。

当前阻塞：缺少云端 Runtime 导致 cloud 推理 502 和推荐为空；平台未提供 web_search/web_fetch；网页 Chat 标明未上线；Skills/Agents 仍为占位；本次原生 Windows Desktop 构建打开窗口时在 WebView 初始化阶段退出。

---

## 九、2026-12-24 补测：Windows Desktop 窗口与托盘登录 / 登出

补测使用 Windows 10（19045）、Desktop 源码 `b9ae954a` 和已运行的 sandbox 平台 API。当前源码构建成功；Desktop 使用独立数据目录和 loopback daemon `127.0.0.1:14344`，原 daemon `127.0.0.1:14343` 仍返回 HTTP 200。

- **Desktop 窗口启动：失败。** 两次前台启动均在窗口显示前退出；第二次的原生堆栈记录 `0xc0000005`，路径为 `app/cmd/app/webview.go` 的 `Webview.Run` → `app/webview/webview.go` 的 `webview.Init` → `C.webview_init`。已定位崩溃阶段，尚未确定底层原因；该结果仅适用于本次构建及环境。
- **Windows 托盘：通过。** 使用 `hidden` 启动后，Windows 通知区域显示 Susan 图标；右键菜单显示 `Open Susan`、`Settings`、`Sign in to Susan Cloud…` 等项。
- **托盘 Sign in：部分通过。** 实际选择登录菜单后，隔离 daemon 在 15:39:37 记录 `POST /api/me` → 401，15:39:38 记录 `POST /api/signin/device` → 200。应用生成指向 sandbox 的验证链接并唤起 Edge，浏览器显示首次设置页；未观察到授权完成，隔离目录未生成 `auth.json`。
- **托盘 Sign out：未验证。** 隔离 Desktop 尚未登录，未出现 `Sign out`，日志没有 `POST /api/signout`。后续验收：在 sandbox 完成授权后，托盘显示 `Sign out` 且本地 `/api/me` 返回 200；实际选择 `Sign out` 后 `/api/signout` 返回 200、隔离会话凭据清除，重新打开菜单恢复 `Sign in to Susan Cloud…`，`/api/me` 恢复 401。
- **15:53 补记：** 隐藏启动的实例也在从托盘打开窗口时触发同一 `C.webview_init` 访问冲突（堆栈含托盘 `wndProc` → `UIRun`），进程退出。退出前 `/api/me` 仍为 401。已恢复原 `susan://` 注册并停止遗留的隔离 daemon；原 `127.0.0.1:14343` 仍返回 200。继续验证托盘登录、登出前需重新启动隔离实例。
- **16:06 手动复测：** 隔离实例重新启动后，daemon 返回 200；随后从托盘打开窗口再次触发 `C.webview_init` 的 `0xc0000005`，Desktop 退出。本轮仅记录到 `/api/me` 返回 401，没有新的登录或登出请求；隔离 daemon 已停止，原 daemon 仍在监听。

本次仅更新报告，未修改产品代码。
