# Susan Logo / Windows exe 图标验收测试报告

- 日期：2026-12-21
- 范围：复查 logo 替换结果，并验收 Windows 桌面 exe 图标构建链路
- 映射约定：`main` → 主 logo；`update` → upgrade/升级 logo；`hello` → 欢迎页 logo
- 测试人：AI 辅助验收
- 运行环境：Windows 10；本机已运行 `dist\windows-susan-app-amd64.exe`（PID 19204，UI `http://127.0.0.1:49445`）；CLI `dist\windows-amd64\susan.exe serve`
- 源图目录：`C:\Users\alber\Pictures\susanlogo\logo-review`
- 关联 backlog：`product/susan_backlog.md` 0001、0022
- 说明：本报告仅供本地 review，不作为仓库提交内容

---

## 验收结论

**结论：通过（有条件）。**

主 logo、欢迎页 logo、升级 logo 的落盘文件与源图一致；运行中的桌面端已能发出新的 `hello.png` / `susan.png`。Windows 构建脚本已在 `go build` 前用 windres 生成 `resource_windows_amd64.syso`，`dist\windows-susan-app-amd64.exe` 在资源管理器中显示 Susan 人像，抽出的 7 张图标图与 `susan.ico` 一致。

未完成项：安装包未重新打包；升级托盘外观切换未在“有更新”状态下肉眼确认；macOS 仅做了资源与命名静态核对；arm64 exe 未在本机实编。

---

## 记录表

| 编号 | 项 | 结果 | 证据 | 备注 |
|---|---|---|---|---|
| L1 | `main.ico` → `app/assets/susan.ico` | 通过 | SHA256 均为 `09fbb9e7…bb60`，372526 字节 | 安装器 `SetupIconFile` 仍指向该文件 |
| L2 | `main.ico` → `app/assets/susan_tray.ico` | 通过 | 与 `main.ico` / `susan.ico` 哈希一致 | `app/wintray/tray.go` `IconName = "susan_tray.ico"` |
| L3 | `update.ico` → `app/assets/susan_tray_upgrade.ico` | 通过 | 与源 `update.ico` 哈希均为 `9d121ed7…6367`；与 main 不同 | `UpdateIconName = "susan_tray_upgrade.ico"` |
| L4 | ICO 多尺寸帧完整 | 通过 | 三份 ICO 均为 7 帧：16/24/32/48/64/128/256，32bpp | |
| L5 | `hello.bmp` → `app/ui/app/public/hello.png` | 通过 | PNG 1024×1024；与 `hello.bmp` 像素一致；SHA256 `0b74e94f…bfc8` | IntroScreen 仍引用 `/hello.png` |
| L6 | `main.bmp` → `app/ui/app/public/susan.png` | 通过 | 与 `hello.png` / `main.bmp` 像素一致；旧 `susan.svg` 已删除 | 源目录里 `main.bmp` 与 `hello.bmp` 本身哈希相同 |
| L7 | 欢迎页代码与文案未回退 | 通过 | `Onboarding.tsx`：`src="/hello.png"`、`alt="Susan waving"`、标题 `Welcome to Susan!` | 对齐 backlog 0001 |
| L8 | IntroScreen 单测 | 通过 | `vitest run Onboarding.test.tsx -t "explains what Susan is…"`：1 passed | |
| L9 | 主界面 Logo 引用 | 通过 | `Logo.tsx` → `/susan.png`；`ChatForm` 与 onboarding 使用该组件 | |
| L10 | 运行态 UI 资源可达 | 通过 | 桌面 UI `GET /hello.png`、`GET /susan.png` 内容哈希与磁盘文件一致；浏览器打开两图均为 Susan 人像 | 普通浏览器打开 `/onboarding` 会因设置接口 403 失败，属桌面端来源校验，不作为 logo 失败 |
| L11 | 桌面进程已加载 main / update ICO | 通过 | `%TEMP%\susan_temp_icon_*` 两份文件哈希分别等于 main 与 update | 运行中的 app 在 16:32 前后写入 |
| L12 | 升级托盘外观切换（有更新时） | 部分通过 / 未触发 | 资源与加载路径已验证；当前更新检查仍指向 `https://ollama.com/api/update`，本次未进入升级托盘态 | 需有 pending update 后再肉眼确认 |
| L13 | 安装器图标与快捷方式路径 | 通过（静态） | `app/ollama.iss`：`SetupIconFile=susan.ico`，快捷方式 `IconFilename={app}\susan.ico`；`setup.bmp` 为 256×256，与 `main.bmp` 缩放到 256 后像素差为 0 | 未重新跑 Inno 打包 |
| L14 | macOS 状态栏 / icns | 通过（静态） | 已提供 `susan*` / `susanUpdate*` 16/32 透明图；`app_darwin.m` 使用 `susan` / `susanUpdate` / `Dark`；旧 `ollama*.png` 仍保留；`icon.icns` 含 icp4–ic10，1024 图为人像；`Info.plist` `CFBundleIconFile=icon.icns` | 真机菜单栏未测。`susanUpdate-16.png` 与源 `update-16.png` 不是逐像素相同，但是同一人像加底部横条的 template 图 |
| L15 | `app/ollama.rc` 声明 exe 图标 | 通过 | 文件含 `1 ICON "assets\\susan.ico"`，并保留 VERSIONINFO，产品名为 Susan | |
| L16 | 构建时生成 `.syso` 且不入库 | 通过 | `scripts/build_windows.ps1` 在 `buildApp` 中调用 `compileAppResources`；产物 `app/cmd/app/resource_windows_amd64.syso`；`git check-ignore` 命中 `cmd/app/*.syso`；`git ls-files` 无已跟踪 syso | 本地仍有旧文件 `app/ollama.syso`，已被忽略，且不在 `app/cmd/app` 包目录，不会链进桌面 exe |
| L17 | 构建产物 exe 带 Susan 图标 | 通过 | `dist\windows-susan-app-amd64.exe` 生成于 2026-12-21 17:37；抽出 7/7 图标图与 `susan.ico` 一致；资源管理器列表图标为人像 | 命令行 `susan.exe` 不含这套图标资源，符合当前设计 |
| L18 | backlog 0022 描述与实现一致 | 通过（文档） | 0022 已改为“构建生成 `resource_windows_${arch}.syso`、不提交 syso”；状态仍为 `否` | 待你确认后再改状态 |

---

## 对照验收标准

### backlog 0001（Welcome logo）

| AC | 结果 |
|---|---|
| 欢迎页顶部显示指定 Susan logo | 通过（资源、代码引用、运行态发出的 `/hello.png` 均为新人像） |
| 图片位于 `app/ui/app/public/hello.png` | 通过 |
| IntroScreen 从 `/hello.png` 加载 | 通过 |
| 标题、说明、功能介绍、Continue 不变 | 通过（单测 + 代码核对） |

### 本次替换约定

| 约定 | 结果 |
|---|---|
| main → 主 logo（应用/托盘/UI Logo/exe） | 通过 |
| update → upgrade logo（托盘升级态） | 资源与加载通过；UI 切换待有更新时确认 |
| hello → 欢迎页 | 通过 |

### backlog 0022（Windows exe 图标）

| AC | 结果 |
|---|---|
| `build_windows.ps1 app` 产出的 exe 显示 `susan.ico` | 通过（资源抽出 + 资源管理器列表图标） |
| 从 exe 抽出的图标图像与 `susan.ico` 一致 | 通过（7/7） |
| 仓库中不出现已提交的 `app.syso` 或 `resource_windows_*.syso` | 通过（当前未跟踪） |

---

## 失败 / 风险项

1. **升级托盘肉眼切换未做完**：L12。更新检查仍是 `ollama.com`，见 backlog 0002。
2. **安装包未重打**：L13 只核了对脚本路径和 `setup.bmp` 内容，没有生成新的 `SusanSetup.exe`。
3. **macOS 真机未测**：L14。状态栏 16/32 template 图细节有限。
4. **PNG / ICNS 大图为白底**：欢迎页、主 Logo、Dock 图标在深色底上可能露白边。欢迎页本身是白底。
5. **运行中的桌面进程早于 17:37 这次 exe 重编**：当前 PID 19204 启动于 16:37。磁盘上的新 exe 图标已核对；若要确认“正在运行的窗口文件图标”，需要先退出再启动 17:37 的 exe。
6. **arm64 资源编译未在本机执行**。
7. **`index.html` 仍引用 `/vite.svg` 作为 favicon**，与本次 logo 替换无关，但窗口页签图标不是 Susan。

---

## 建议后续

1. 本报告只给你 review，不要随 logo / 构建改动一起提交。当前暂存区里已有旧报告 `test/reports/acceptance-report-logo-2026-12-11.md`，提交前请先撤出。
2. 人为制造或 mock 更新可用状态，确认托盘切到 upgrade 图标。
3. 需要的话再打一次 Windows 安装包，确认 `SusanSetup.exe`、开始菜单和快捷方式。
4. 在 macOS 上确认菜单栏 `susan` / `susanUpdate` 与 Dock `icon.icns`。
5. 0022 状态等你验收通过后再改为完成。
