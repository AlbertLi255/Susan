---
name: Fix 0025 Device Flow
overview: 按 backlog 0025 的最安全最小改动，一并修复客户端网页验证登录的 13 项安全问题；覆盖 susan-desktop 与已打开的 susan-platform，随后做本机 sandbox 复测并给出不含秘密值的 report。
todos:
  - id: desktop-h1-l2
    content: "Desktop: daemon.token auth + tighten CORS on 5 account routes; /api/me 401 no longer starts Device Flow; clients send token and call /api/signin/device explicitly"
    status: completed
  - id: desktop-m2-m4-m7-l4
    content: "Desktop: signout revoke=true; allowlist login verification hosts; tighten ~/.susan, private key, daemon.token; Windows auth.json DACL failure aborts save"
    status: completed
  - id: platform-h2-l1-m1
    content: "Platform: /device requires retyped user_code; unauthenticated lookup returns status only; rate-limit the four device auth routes"
    status: completed
  - id: platform-m3-m5-m6-l3
    content: "Platform: refresh jti hash rotation; cookie-only web session; Secure cookie on HTTPS or debug=false; keep L3 SECRET_KEY production check"
    status: completed
  - id: tests-sandbox-report
    content: Update/add tests, rerun local sandbox against 14343/8000/3000, write a secret-free report
    status: completed
isProject: false
---

# 修复 0025 Device Flow 13 项安全问题

## 范围与原则

按 [product/susan_backlog.md](D:\projects\susan\susan-desktop\Susan\product\susan_backlog.md) 的 **0025** 施工，不以 0026 Canvas 初版建议直接开工。

- 13 项都按最安全目标修，每项只做达成该目标的最小改动。
- 保留现有 Device Flow 主路径；不改模型推理、Registry、Chat 业务流程。
- 桌面/CLI/daemon 改 [susan-desktop](D:\projects\susan\susan-desktop\Susan)；平台改 [susan-platform](D:\projects\susan\susan-web\susan-platform)。
- 修完后按 0026 的本机范围复测：`127.0.0.1:14343`、`localhost:8000`、`localhost:3000`。测出回归再修。
- 最后给出 report；不记录用户码、设备码、令牌、私钥或数据库口令。
- 不提交 git，除非你另行要求。

```mermaid
sequenceDiagram
    participant Desktop as DesktopOrCLI
    participant Daemon as LocalDaemon
    participant Browser as PlatformWeb
    participant API as PlatformAPI
    Desktop->>Daemon: POST /api/signin/device with daemon.token
    Daemon->>API: POST /auth/device
    Daemon-->>Desktop: user_code and verification URI
    Desktop->>Browser: open allowlisted /device URL
    Browser->>API: login cookie then retype user_code
    Browser->>API: POST /auth/device/authorize
    Daemon->>API: POST /auth/token
    Daemon-->>Desktop: local session in auth.json
```

## 桌面端：H1 / M2 / M4 / M7 / L2 / L4

### H1：账号接口本地鉴权 + 收紧这 5 路 CORS

现状：[`server/routes.go`](D:\projects\susan\susan-desktop\Susan\server\routes.go) 的 `/api/me`、`/api/signout`、`/api/signin/device`、`/api/balance`、`/api/usage` 无本地鉴权；[`envconfig/config.go`](D:\projects\susan\susan-desktop\Susan\envconfig\config.go) 的 `AllowedOrigins()` 放行任意 localhost 端口。`~/.susan/daemon.token` 尚不存在。

做法：

- `susan serve` 启动时确保 `~/.susan/daemon.token` 存在，权限与凭据文件同级收紧。
- 仅上述 5 路（含 `GET/POST /api/signin/device`）校验该 token；缺/错返回 401。本地模型接口不动。
- 这 5 路不再对任意 localhost 端口回 CORS。全局 `AllowedOrigins()` 不改，避免带动模型接口。
- Desktop 页面走 UI 同源代理，浏览器拿不到 `~/.susan` 文件。由 [`app/ui/ui.go`](D:\projects\susan\susan-desktop\Susan\app\ui\ui.go) 代理和原生请求注入 token；CLI [`api/client.go`](D:\projects\susan\susan-desktop\Susan\api\client.go) 读文件后带上。不把 token 暴露给前端 JS。

### L2：`POST /api/me` 未登录只返回 401

现状：[`server/account.go`](D:\projects\susan\susan-desktop\Susan\server\account.go) 的 `writeUnauthorized()` 会调用 `signinURL()`，从而 `Start` Device Flow。[`app/ui/app/src/api.ts`](D:\projects\susan\susan-desktop\Susan\app\ui\app\src\api.ts) 的 `fetchConnectUrl()` 和 [`app/cmd/app/app.go`](D:\projects\susan\susan-desktop\Susan\app\cmd\app\app.go) 的 `fetchSigninURL()` 依赖 401 里的 `signin_url`。

做法：

- `/api/me` 的 401 不再启动 Device Flow，也不再带 `signin_url`。
- `fetchConnectUrl`、Desktop `susan://connect`、CLI 未登录提示改为显式 `POST /api/signin/device`。
- 云端推理 401 的 `signin_url` 不在 L2 范围内，保持现状。

### M2：Desktop 退出默认 revoke

现状：`disconnectUser()` 只 `POST /api/signout`，不带 body。daemon 已支持 `{"revoke": true}`，失败会返回错误且不删本地凭据。

做法：

- [`disconnectUser()`](D:\projects\susan\susan-desktop\Susan\app\ui\app\src\api.ts) 改为 `revoke: true`；吊销失败则退出失败。
- Windows 托盘 [`app/cmd/app/app_windows.go`](D:\projects\susan\susan-desktop\Susan\app\cmd\app\app_windows.go) 的 Signout 同样带 `revoke: true`。
- CLI 继续保留 `--revoke`，不改成默认吊销。

### M4：只校验登录验证 URL 的 host

现状：[`auth/platform/flow.go`](D:\projects\susan\susan-desktop\Susan\auth\platform\flow.go) 原样转发平台返回的 `verification_uri_complete`；[`webview.go`](D:\projects\susan\susan-desktop\Susan\app\cmd\app\webview.go)、[`cmd/login.go`](D:\projects\susan\susan-desktop\Susan\cmd\login.go) 只检查 `http/https`。

做法：

- 允许的 host 仅限当前 `SUSAN_DOT_COM` / `SUSAN_DOT_COM_URL`、`SUSAN_CLOUD_HOST`，以及本地联调 `localhost` / `127.0.0.1`。
- daemon 收到非法 host 时把 flow 标失败，不把该 URL 交给客户端。
- Desktop/CLI 打开登录验证链接前再核一次；其他外链不收紧。

### M7 / L4：目录、私钥、auth.json 权限

现状：[`cmd/cmd.go`](D:\projects\susan\susan-desktop\Susan\cmd\cmd.go) 用 `0755` 创建 `~/.susan`，私钥只写 POSIX `0600`。Windows [`hardenCredentialsFile`](D:\projects\susan\susan-desktop\Susan\auth\platform\credentials_windows.go) 已存在，但 [`SaveCredentials`](D:\projects\susan\susan-desktop\Susan\auth\platform\credentials.go) 在 DACL 失败时只打警告并继续落盘。

做法：

- 复用现有 Windows DACL，收紧 `~/.susan`、`id_ed25519`、`daemon.token`。
- 启动时过宽则收紧；失败则拒绝用于登录。
- Windows 上 `auth.json` DACL 失败则保存失败，不写出可用凭据。

H2 的桌面侧只保持现有 `user_code` 展示：Settings / Onboarding / DisplayLogin / CLI。

## 平台端：H2 / M1 / M3 / M5 / M6 / L1 / L3

### H2 + L1：`/device` 再输入本机码；未登录 lookup 只返回 status

现状：[`web/app/device/page.tsx`](D:\projects\susan\susan-web\susan-platform\web\app\device\page.tsx) 从 URL 取码后可直接 Allow。[`get_authorize_status`](D:\projects\susan\susan-web\susan-platform\backend\app\api\auth_device.py) 未登录也返回设备名、客户端名、公钥前缀。

做法：

- 即使 URL 带码，Allow 前也必须再输入一次，并与查询结果一致。
- 提示只有本机刚发起的登录才允许。
- 不改协议，不取消 `verification_uri_complete`。
- 未登录 lookup 只返回 `status`；登录后再返回设备详情。页面在登录后带 cookie 再查详情。

### M1：认证接口复用现有 rate_limiter

在 [`auth_device.py`](D:\projects\susan\susan-web\susan-platform\backend\app\api\auth_device.py) 的 `POST /auth/device`、`GET /auth/device/authorize/{user_code}`、`POST /auth/device/authorize`、`POST /auth/token` 调用现有 [`rate_limiter.check`](D:\projects\susan\susan-web\susan-platform\backend\app\services\rate_limiter.py)，阈值沿用 `settings.rate_limit_per_minute`（默认 60/分钟）。超限 429。不引入新限流组件。

### M3：refresh jti 轮换，不引入 Redis

- [`devices`](D:\projects\susan\susan-web\susan-platform\backend\app\models\device.py) 增加当前 refresh jti 哈希列；新增 Alembic `016_*`。
- [`create_device_token_pair`](D:\projects\susan\susan-web\susan-platform\backend\app\core\security.py) 写入 `jti`；签发时存哈希。
- 换票校验当前 jti 并轮换；旧 jti 重放则拒绝，并作废该设备 refresh。

### M5：网页会话只保留 HttpOnly Cookie

现状：登录把 `access_token` 写入 `localStorage.token`；[`authFetch`](D:\projects\susan\susan-web\susan-platform\web\lib\api.ts) 先 `requireToken()` 再带 Bearer。

做法：

- 不再写入 `localStorage.token`；启动时清除旧 token。
- `authFetch` 只靠 `credentials: "include"` 与 HttpOnly `susan_session`。
- 原用 `getToken()` 判断登录的页面改走 `/api/auth/me`：signin/signup、Navbar、account、chat、device。
- Chat 只改鉴权取票方式，不改对话业务流程。

### M6 / L3：Cookie Secure；生产 SECRET_KEY 校验保持

- 不改 `debug` 默认 `True`。
- Cookie 在 HTTPS（含 `X-Forwarded-Proto`）或 `debug=false` 时加 `Secure`。
- 生产部署继续强制 `DEBUG=false`（现有 `deploy/.env.production.example`）。
- L3 不改本地默认密钥字符串；`DEBUG=false` 时继续用现有 `validate_production_config` 拒绝默认/过短 `SECRET_KEY`。若现有校验已满足，L3 只验证不改代码。

## 测试

桌面：

- 更新 [`server/account_test.go`](D:\projects\susan\susan-desktop\Susan\server\account_test.go)、[`server/signin_device_test.go`](D:\projects\susan\susan-desktop\Susan\server\signin_device_test.go)、[`app/ui/app/src/api.test.ts`](D:\projects\susan\susan-desktop\Susan\app\ui\app\src\api.test.ts)。
- 新增 daemon.token、5 路 CORS、验证 URL host、Windows DACL 失败不落盘的测试。
- 跑 `go test ./auth/platform ./server ./api ./cmd` 以及相关前端测试。0026 已记录的 `go test ./server` 里与云端默认主机、模型推荐有关的既有失败，不纳入本次 Device Flow 范围，但会在 report 里单独注明。

平台：

- 扩展 [`test_device_flow.py`](D:\projects\susan\susan-web\susan-platform\backend\app\tests\test_device_flow.py)：限流 429、lookup 脱敏、refresh 轮换与重放、已守住控制仍成立。
- 更新 [`test_web_session.py`](D:\projects\susan\susan-web\susan-platform\backend\app\tests\test_web_session.py) 的 Secure 断言；L3 继续跑 [`test_startup.py`](D:\projects\susan\susan-web\susan-platform\backend\app\tests\test_startup.py)。

## Sandbox 复测与 report

本机服务就绪后复测 0026 项，并补 0025 新验收：

- 任意 localhost 端口不能再读上述 5 个账号接口。
- 不输入本机码不能 Allow。
- 认证接口打满阈值返回 429。
- Desktop 退出后设备消失且旧 refresh 失效。
- 旧 refresh 重放失败。
- 非法验证主机不打开。
- 登录后无 `localStorage` token。
- HTTPS 或 `debug=false` 时 Cookie 含 Secure。
- 其他本地用户打不开私钥和 `auth.json`。
- 未登录 lookup 不返回设备详情。
- whoami 401 不创建设备码。
- DACL 失败不落盘凭据。
- 原已通过项继续通过：loopback 监听、Host/Origin 防护、`device_code` 不进本地 API、授权须登录、令牌绑设备、跨账号抢公钥 403。

`/device` 页用浏览器走一遍：带码打开、未再输入不能 Allow、再输入本机码后可以 Allow。

Report 写到 [`test/reports/`](D:\projects\susan\susan-desktop\Susan\test\reports)，并在对话里给出摘要。内容包括 13 项各自改动、测试结果、sandbox 通过/失败、未纳入事项。不含秘密值。0025 状态等你确认 report 后再改。
