# Susan Logo 替换验收测试报告

- 日期：2026-12-11
- 范围：用 `C:\Users\alber\Pictures\susanlogo\logo-review` 中的图替换主 logo、升级 logo、欢迎页 logo
- 映射约定：`main` → 主 logo；`update` → upgrade/升级 logo；`hello` → 欢迎页 logo
- 测试人：AI 辅助验收
- 运行环境：Windows 10；Vite `http://localhost:5173`；桌面端 `go run ./app/cmd/app --dev`（临时库 `.tmp-logo-check/db.sqlite`）
- 关联 backlog：`product/susan_backlog.md` 0001（Welcome 页 logo）

---

## 验收结论

**结论：通过（有条件）。**

主 logo、欢迎页 logo、升级 logo 的资源落盘与代码引用正确；运行态已确认 UI 静态资源可访问，且桌面进程已同时加载 main / update 两套托盘 ICO。升级托盘的 UI 切换依赖“有可用更新”状态，本次未触发该状态，升级外观切换记为部分验证。

macOS 资源已在同日后续修复：状态栏改为代码期望的 `susan*` 命名，并重建 `icon.icns`（详见下方 L14）。

---

## 记录表

| 编号 | 项 | 结果 | 证据 | 备注 |
|---|---|---|---|---|
| L1 | `main.ico` → `app/assets/susan.ico` | 通过 | SHA256 均为 `09FBB9…BB60`，大小 372526 | 安装器图标来源 `app/ollama.iss` `#define MyIcon ".\assets\susan.ico"` |
| L2 | `main.ico` → `app/assets/susan_tray.ico` | 通过 | 与 `main.ico` / `susan.ico` 哈希一致 | `app/wintray/tray.go` `IconName = "susan_tray.ico"` |
| L3 | `update.ico` → `app/assets/susan_tray_upgrade.ico` | 通过 | 与源 `update.ico` 哈希均为 `9D121E…6367`；与 main 哈希不同 | `UpdateIconName = "susan_tray_upgrade.ico"` |
| L4 | ICO 多尺寸帧完整 | 通过 | 三份 ICO 均为 7 帧：16/24/32/48/64/128/256 | 适合托盘与窗口图标缩放 |
| L5 | `hello.bmp` → `app/ui/app/public/hello.png` | 通过 | `hello.png` 1024×1024，SHA256 `0B74E9…BFC8`；Vite `GET /hello.png` → 200，内容哈希一致 | 欢迎页 IntroScreen 引用 `/hello.png` |
| L6 | `main.bmp` → `app/ui/app/public/susan.png` | 通过 | 与 `hello.png` 内容哈希一致（源 `main.bmp`/`hello.bmp` 本就相同）；`GET /susan.png` → 200 | `Logo.tsx` 已改为 `/susan.png`，旧 `susan.svg` 已删除 |
| L7 | 欢迎页代码与文案未回退 | 通过 | `Onboarding.tsx` IntroScreen：`src="/hello.png"`、`alt="Susan waving"`、标题 `Welcome to Susan!` | 对齐 backlog 0001 AC |
| L8 | IntroScreen 单测 | 通过 | `vitest run Onboarding.test.tsx -t "explains what Susan is…"`：1 passed | 确认欢迎文案与图片 alt 顺序仍正确 |
| L9 | 主界面 Logo 引用 | 通过 | `Logo.tsx` → `/susan.png`；用于 `ChatForm` 新会话与 onboarding 后续页 `OnboardingIcon` | 已去掉对旧 SVG 的 `dark:invert` |
| L10 | 运行态 UI 资源可达 | 通过 | Vite 5173 对 `/hello.png`、`susan.png` 均 200；桌面 API `GET /api/v1/settings` → 200 | 开发态 app 进程仍在（PID 见当时日志） |
| L11 | 桌面进程已加载 main / update ICO | 通过 | `%TEMP%\susan_temp_icon_*`：一份哈希=MAIN，一份=UPDATE，均为 372526 字节，时间戳约 16:39 | `wintray` 启动时写入；证明两套图标都已从 embed 载入 |
| L12 | 升级托盘外观切换（有更新时） | 部分通过 / 未触发 | 资源与加载路径已验证；本次更新检查访问 `ollama.com` 失败，未进入 `UpdateAvailable` 托盘切换 | 需在有 pending update 或 mock 更新态时再做肉眼确认 |
| L13 | 安装器快捷方式图标路径 | 通过（静态） | `app/ollama.iss` 仍指向 `susan.ico`，该文件已换成 main | 未实际跑 Inno 打包 |
| L14 | macOS 状态栏 / icns | 通过（静态） | 已提供 `susan{,@2x,Dark,@2x}.png` 与 `susanUpdate{,@2x,Dark,@2x}.png`（16/32，透明模板）；删除全部 `ollama*.png`；`icon.icns` 含 icp4–ic10（16–1024），内容为 main 人像；`Info.plist` / DMG `--volicon` 仍指向该 icns | 与 `app_darwin.m` 的 `susan`/`susanUpdate`/`susanDark`/`susanUpdateDark` 命名对齐；真机菜单栏渲染待 macOS 环境确认 |

---

## 对照验收标准

### backlog 0001（Welcome logo）

| AC | 结果 |
|---|---|
| 欢迎页顶部显示指定 Susan logo | 通过（资源 + IntroScreen 引用 + Vite 实发内容为新人像图） |
| 图片位于 `app/ui/app/public/hello.png` | 通过 |
| IntroScreen 从 `/hello.png` 加载 | 通过 |
| 标题、说明、功能介绍、Continue 不变 | 通过（单测 + 代码核对） |

### 本次替换约定

| 约定 | 结果 |
|---|---|
| main → 主 logo（应用/托盘/UI Logo） | 通过 |
| update → upgrade logo（托盘升级态） | 资源与加载通过；UI 切换待有更新时确认 |
| hello → 欢迎页 | 通过 |

---

## 失败 / 风险项

1. **升级托盘肉眼切换未做完**：L12。代码路径与 ICO 内容已确认，但本次没有可用的 update-pending 状态。
2. **更新检查域名仍指向 ollama.com**：与 backlog 0002 相关，不影响 logo 文件本身，但会阻碍真实“有更新”场景演示。
3. **PNG 由 BMP 转换，白底不透明**：欢迎页与 Logo 在深色背景下可能露白边；当前 Intro/欢迎流为 `light-only` 白底，影响有限。
4. **macOS 真机未测**：状态栏为 template 小图，16/32 细节有限；需在 macOS 上确认浅色/深色菜单栏与 Dock/`icon.icns` 观感。

---

## 建议后续

1. 人为制造或 mock `UpdateAvailable`，肉眼确认托盘切到带「该更新了」的 update 图标后再切回。
2. 正式打包 Windows 安装包，确认开始菜单 / 快捷方式 / 安装向导图标为 main。
3. 在 macOS 上打包/运行一次，确认菜单栏 `susan`/`susanUpdate` 与 Dock `icon.icns`。
