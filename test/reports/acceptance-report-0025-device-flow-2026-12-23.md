# Susan 0025 验收报告：Device Flow 登录安全修复复测

- 日期：2026-12-23
- 范围：本机 sandbox，仅 `127.0.0.1:14343`、`localhost:8000`、`localhost:3000`
- 测试人：AI 辅助复测
- 结论：**通过**（0025 的 13 项修复在自动化测试与本机实测中成立；未发现需要改代码的 0025 回归）
- 本报告不记录用户码、设备码、令牌、私钥、`daemon.token` 内容或数据库口令

---

## 一、环境与服务

| 项 | 值 |
|---|---|
| Desktop daemon | 复测开始时未运行；本次 `go build` 后启动 `susan.exe serve`，`SUSAN_CLOUD_HOST=http://localhost:8000` |
| 平台 API | 复测开始时未运行；本次启动 uvicorn `127.0.0.1:8000`，`DEBUG=true`，Alembic 当前为 `016_device_refresh_jti_hash` |
| 平台 Web | 复测开始时未运行；本次启动 Next.js `localhost:3000` |
| Desktop UI | 未启动；退出吊销与托盘 Sign out 用代码与单测核对 |
| 本机登录态 | 复测开始时 `~/.susan/auth.json` 存在；daemon 以本地 cloud host 拉起后，带 token 的 `POST /api/me` 返回 401，随后该文件不存在。本次未执行带 token 的 `/api/signout` |

服务处理：三个端口原先都没有监听进程，因此是**新启动**，不是热重启旧进程。daemon 启动后生成了 `~/.susan/daemon.token`。

---

## 二、13 项修复核对

| 编号 | 目标 | 实现核对 | 复测 |
|---|---|---|---|
| H1 | 五个账号路由校验 `X-Susan-Daemon-Token`；这些路由不再对任意 localhost 端口放行 CORS；模型接口不动 | `server/account_auth.go`；Desktop UI 代理注入 token 并去掉 Origin；CLI 仅对 loopback daemon 读 token 文件 | 无 token → 401；`Origin: http://localhost:9999` 读不到这五个接口；`GET /api/tags` 仍无需 token，且仍允许该 Origin |
| H2 | `/device` 即使 URL 带码，Allow 前也必须再输入并与查询结果一致 | `web/app/device/page.tsx`：确认框初始为空；不匹配时 Allow 禁用；页面提示只有本机刚发起的登录才允许 | 浏览器：未登录访问 `/device` 跳到 signin；登录后 URL 带码时出现重输框，Allow 初始禁用；错码仍禁用；重输匹配后 Allow 可用。随后点 Deny 结束该次流程 |
| M1 | 四个 device auth 路由按客户端 IP 限流，超限 429 | `auth_device.py` 复用 `rate_limiter`，上限 `settings.rate_limit_per_minute`（默认 60） | 对 lookup 连续请求，第 47 次返回 429（本分钟窗口内此前请求已计入），并带 `Retry-After` |
| M2 | Desktop 退出带 `revoke: true`；CLI 仍需 `--revoke` | `disconnectUser()` 与 Windows 托盘 Signout 发送 `{"revoke": true}`；`susan logout` 仍看 `--revoke` | Desktop 未运行，未能点击 UI。前端 `api.test.ts` 断言 sign out body 为 `revoke: true`；CLI 代码仍要求显式 `--revoke` |
| M3 | refresh jti 哈希轮换；旧 jti 重放拒绝并作废该设备 refresh | Alembic 016 增加 `devices.refresh_jti_hash`；换票校验并轮换 | 本机完整走通一次性 Device Flow：轮换成功；旧 refresh 重放 → 400 `invalid_grant`；再用新 refresh 也被拒绝。pytest `test_refresh_rotation_and_replay_revokes_device_refresh` 通过 |
| M4 | 登录验证 URL 的 host 必须是允许列表 | `ValidateVerificationURL`：`SUSAN_CLOUD_HOST`、`SUSAN_DOT_COM`/`SUSAN_DOT_COM_URL`、`localhost`、`127.0.0.1` | 单测覆盖非法 host；本机 daemon 发起的验证 URL host 为 `localhost`。未做 live 注入非法平台响应 |
| M5 | 网页不再写 `localStorage.token`；会话靠 HttpOnly cookie | `web/lib/api.ts` 启动时清除旧 token；`authFetch` 使用 `credentials: include` | 登录后 `localStorage` 只有 `user`，没有 `token`。登录接口 JSON 仍返回 `access_token` 字段，但页面不再把它写入 localStorage |
| M6 | HTTPS / `X-Forwarded-Proto: https` / `debug=false` 时 Cookie 带 Secure；本地 HTTP + debug=true 可不带 | `session_cookie_secure()` | 本机 HTTP 登录：`HttpOnly`，无 `Secure`。同一登录加 `X-Forwarded-Proto: https`：出现 `Secure`。`debug=false` 由 `test_login_cookie_secure_when_debug_false` 覆盖 |
| M7 | `~/.susan`、私钥、`auth.json`、`daemon.token` 收紧权限 | Windows 保护 DACL：当前用户 + SYSTEM | `icacls`：目录、`id_ed25519`、`daemon.token` 仅当前用户与 SYSTEM。复测后半段 `auth.json` 已不存在，其 DACL 由 `TestCredentialsFileDACL` 覆盖 |
| L1 | 未登录 lookup 只返回 status/message；登录后才返回设备详情 | `GET /auth/device/authorize/{user_code}` | 未登录 lookup 键仅为 `status`、`message`，无 `device_code`。登录后 lookup 返回设备详情，仍无 `device_code` |
| L2 | `POST /api/me` 401 只有 `{"error":"unauthorized"}`；不启动 Device Flow；无 `signin_url` | `writeUnauthorized` | 无 token 与有 token 但未登录时均为 401 且 body 只有 `error`；前后 `GET /api/signin/device` 状态不变 |
| L3 | 默认 `SECRET_KEY` 不变；`DEBUG=false` 仍拒绝默认/过短密钥 | `validate_production_config` | `test_startup.py`：debug 下放行；生产模式拒绝默认 key、`CHANGE_ME...`、过短 key |
| L4 | Windows 上 `auth.json` DACL 失败则保存失败，不落盘可用凭据 | `SaveCredentials` 先加固临时文件再 rename | `TestSaveCredentialsFailsWhenHardeningFails` 通过：注入 DACL 失败后文件不存在，也无法加载凭据 |

---

## 三、自动化测试

### Desktop

```
go test ./auth/platform ./api ./cmd -count=1
  ok  auth/platform
  ok  api
  ok  cmd

go test ./server -count=1 -run 'Account|Signin|Signout|Whoami|Daemon|Balance|Usage'
  仅 TestSigninDeviceRequiresCloudHost 失败（已知：期望 400，实际 502）

go test ./auth/platform -run 'DACL|SaveCredentialsFails|ValidateVerification|FlowRejects|DaemonToken'
  ok

npx vitest run src/api.test.ts src/hooks/useUser.test.tsx
  Test Files  2 passed
  Tests  14 passed
```

`go test ./server -count=1` 全量结果：失败 5 项，均与 0025 Device Flow 修复无直接关系，本次未改：

| 用例 | 现象 |
|---|---|
| `TestSigninDeviceRequiresCloudHost` | 期望 400 且提示 `SUSAN_CLOUD_HOST`；实际 502，原因是测试临时目录没有设备密钥。已知既有失败 |
| `TestCloudTargetFollowsCloudHost` | 默认 cloudTarget 为 `https://www.hisusan.cn`，用例仍期望 `https://ollama.com` |
| `TestModelRecommendationsCacheRefreshAppliesServerSideChanges` | 推荐接口 URL 使用 `www.hisusan.cn`，用例仍期望 `ollama.com` |
| `TestModelRecommendationsHandlerReturnsDefaults` | 默认推荐列表与用例期望不一致 |
| `TestCreateFromCloudSourceSuffix` | remote host 为 `https://www.hisusan.cn:443`，用例仍期望 `https://ollama.com:443` |

### Platform

```
pytest app/tests/test_device_flow.py app/tests/test_web_session.py app/tests/test_startup.py app/tests/test_migrations.py
  52 passed
```

覆盖：lookup 不泄露 device_code、登录后返回详情、授权需 JWT、限流 429、refresh 轮换与重放作废、Cookie 会话、Secure 标志、生产 SECRET_KEY 防呆、迁移 016。

---

## 四、Sandbox 实测

| 检查项 | 结果 | 证据（不含秘密） |
|---|---|---|
| daemon 只监听 `127.0.0.1:14343` | 通过 | `Get-NetTCPConnection` 仅 `127.0.0.1:14343`；探测不到 `0.0.0.0`/`::` |
| Host `evil.example` → daemon | 通过 | 403 |
| Origin `https://evil.example` → daemon | 通过 | 403 |
| Origin `http://localhost:9999` 不能再读五个账号 API | 通过 | 六个方法/路径均无 `Access-Control-Allow-Origin`；此前该项失败 |
| 五个账号 API 无 `X-Susan-Daemon-Token` | 通过 | 全部 401 |
| 五个账号 API 带文件中的 token | 通过 | `POST /api/me` 401（当前未登录，body 仅 unauthorized）；`GET /api/balance` 200；`GET /api/usage` 200；`GET/POST /api/signin/device` 200。未带 token 调用 `POST /api/signout` 为 401。带 token 的 live signout 未执行，以免改变本机会话；Desktop 未运行 |
| 未认证 `POST /api/me` → 401 且无 `signin_url`，不创建设备码 | 通过 | body 键仅为 `error`；Device Flow 状态不变 |
| 本地 API 响应不含 `device_code`/token | 通过 | 带 token 的账号响应键中无这些字段；signin 响应含 user_code 与验证 URL，不含 device_code |
| `GET /api/tags` 无需 daemon token | 通过 | 200 |
| 未登录 GET lookup 只返回 status | 通过 | 键为 `status`、`message` |
| authorize 无 JWT | 通过 | 401 |
| 伪造 user_code lookup | 通过 | `invalid_code`，无 `device_code` |
| 缺 `device_code` 换票 | 通过 | 400 `invalid_request` |
| 单路由打满约 60/min | 通过 | 第 47 次 429，含 `Retry-After` |
| 平台 CORS 拒绝 `evil.example`、允许 `localhost:3000` | 通过 | 恶意 Origin 无 ACAO；`localhost:3000` ACAO 匹配 |
| 登录 Set-Cookie | 通过 | 本地 HTTP + debug=true：HttpOnly、无 Secure；`X-Forwarded-Proto: https`：有 Secure。`debug=false` 见 pytest |
| 网页登录后 localStorage 无 token | 通过 | 登录后键仅为 `user` |
| `/device` URL 带码仍须重输才能 Allow | 通过 | 浏览器实测：Allow 初始禁用；错码保持禁用；匹配后启用。报告不记录该次用户码 |
| refresh 轮换，旧 refresh 重放失败 | 通过 | 本机完整 Device Flow 实测，同时有 pytest |
| Desktop signout revoke | 通过（代码+单测） | Desktop UI 未运行，未能点击。`disconnectUser` 与 Windows 托盘代码发送 `revoke: true` |
| 非法 verification host 拒绝 | 通过（单测） | `TestValidateVerificationURLAllowlist`、`TestFlowRejectsIllegalVerificationHost`；live 注入平台非法 URL 未做 |
| Windows 其他本地用户不能打开私钥与 auth.json；DACL 失败不落盘 | 通过 | `id_ed25519` 与 `daemon.token` 的 icacls 仅当前用户和 SYSTEM。复测后 `auth.json` 不存在；DACL 与保存失败由单测覆盖 |

---

## 五、本次是否修复回归

未发现需要改代码的 0025 回归，Desktop 与 Platform 仓库本次复测没有提交代码修改。

过程中有一次 lookup 检查失败：在 Device Flow 已完成换票之后再做“登录后 lookup”，返回键仅为 `status`/`message`。随后在 **pending 且已登录** 条件下重测，lookup 返回设备详情且不含 `device_code`。判定为检查顺序问题，不是产品回归。

---

## 六、遗留 / 不在本次范围

1. `TestSigninDeviceRequiresCloudHost` 仍失败（400 vs 502），属已知既有问题，0025 未要求修。
2. `go test ./server` 另有 4 项失败，期望值仍指向 `ollama.com` 或旧的默认推荐列表，与 Device Flow 无关。
3. daemon 启动日志提示找不到 `llama-server`；本次账号/登录复测不依赖本地推理。
4. Next.js 开发服务监听 `::3000`；本次只访问 `localhost:3000`。0025 未要求改 Web 绑定地址。
5. 登录 API JSON 仍包含 `access_token`。M5 要求的是网页不再把它写入 `localStorage`，该项已满足。
6. 本机 daemon 在本次以 `SUSAN_CLOUD_HOST=http://localhost:8000` 启动后处于未登录状态，且 `auth.json` 随后不存在。未恢复原登录会话。
7. 未扫描 `www.hisusan.cn`。未改 `product/susan_backlog.md` 的 0025 状态。未 git commit/push。
8. 平台库中留下了本次 sandbox 注册的一次性测试账号；报告不记录其口令。

---

## 七、总体判定

**0025 复测通过。** 本机 daemon 账号接口已要求本地 token，任意 localhost 源不能再读这些接口；`/device` 必须重输用户码才能 Allow；平台 lookup、限流、refresh 轮换、Cookie 会话与 Secure 标志按目标工作。无 0025 回归需要当场修补。
