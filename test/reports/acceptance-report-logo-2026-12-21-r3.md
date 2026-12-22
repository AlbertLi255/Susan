# Susan Logo / 图标改动验收测试报告（R2–R5 修复复检）

- 日期：2026-12-21
- 范围：针对 2026-12-21-r2 报告中的 R2–R5，对**当前暂存区**改动复检
- 前置决策：R1 不修；R2 增加 20×20；R3/R4 做圆角；R5 sandbox 内实编；R6/R7 不处理
- 环境：Windows / PowerShell 5 / Go 工具链 / Python 3.14 + Pillow / MSYS2 clang64（llvm-windres 与 GNU windres）
- 本报告取代 r2 关于 R2–R5 的结论

---

## 结论

**通过。** 四项修复均按决策落地，且核心链路（ICO → rc → syso → exe 资源、arm64 实编、Go 链接、前端引用）在本机端到端可验证。

R1（无真实透明）按要求保留，作为已知残留记录，不计入不通过。

---

## 逐项复检

### R2 托盘图标补 20×20 —— 通过

| 项 | 实测 |
|---|---|
| `susan_tray.ico` | 374,262 B，帧：**16 / 20 / 24 / 32 / 48** / 64 / 128 / 256 |
| `susan_tray_upgrade.ico` | 374,262 B，同上 8 帧 |
| 帧有效性 | 逐帧独立解码，声明的宽度与解码尺寸**全部一致**（含新增 20×20） |
| SHA256 | tray `B610A5C84ADA…`、upgrade `98B034F97112…`，与 `susan.ico`（`09FBB9E7E3A5…`）已不同 |

备注（非阻塞）：规格原为 5 帧（16/20/24/32/48），实际保留 64/128/256 三帧。

### R3 `setup.bmp` 圆角 —— 通过

| 项 | 实测 |
|---|---|
| 尺寸/位深 | 256×256、32bpp、262,198 B、DIB 头 40 字节（BI_RGB） |
| 圆角 | 四角 alpha=0（RGBA `255,255,255,0`），上/左边缘中点 alpha=255，圆角内缩 **45 px（17.6%）** |
| 透明占比 | 3.89%（仅四角圆角区） |
| 安装器配置 | `WizardSmallImageFile=.\assets\setup.bmp`；**新增 `WizardImageAlphaFormat=defined`** |
| 兼容性 | Inno Setup ≥ 5.5.7 起 `WizardImageFile`/`WizardSmallImageFile` 支持 32 位带 alpha 位图；`defined` 对应"非预乘 alpha"，与当前像素数据（角部 RGB 为白、alpha=0）匹配 |

### R4 `icon.icns` 圆角 —— 通过

| 层 | 尺寸 | alpha | 角像素 | 圆角内缩 |
|---|---|---|---|---|
| icp4 | 16 | (0,255) | 0 | 1 px / 6.2% |
| icp5 | 32 | (0,255) | 0 | 3 px / 9.4% |
| icp6 | 64 | (0,255) | 0 | 9 px / 14.1% |
| ic07 | 128 | (0,255) | 0 | 21 px / 16.4% |
| ic08 | 256 | (0,255) | 0 | 45 px / 17.6% |
| ic09 | 512 | (0,255) | 0 | 97 px / 18.9% |
| ic10 | 1024 | (0,255) | 0 | 203 px / 19.8% |

- 文件 788,711 B，icns 头部声明长度与文件实际长度一致。
- 各层角部透明、边缘中点不透明，符合圆角外形；大尺寸内缩比例贴近 macOS squircle。
- 菜单栏 8 个 template PNG 仍为透明（透明占比 0.843–0.93），未受本次圆角改动影响。

### R5 arm64 资源实编 —— 通过（sandbox 实测）

| 项 | 实测 |
|---|---|
| 实编命令 | `llvm-windres -F aarch64-w64-mingw32 -i ollama.rc -O coff -o <tmp>`（cwd=`app`） |
| 产物 | 373,912 B，**machine=0xAA64**，`RT_ICON`×7 尺寸与 `susan.ico` 帧逐一相等，`RT_GROUP_ICON`×1、`RT_VERSION`×1 |
| 已存在的 `resource_windows_arm64.syso` | machine=0xAA64，7 个 RT_ICON，按序 DIB 宽度 16/24/32/48/64/128/256 全部正确 |
| 混合架构共存 | 同目录放 amd64 + arm64 syso，`go build`（GOOS=windows）在 amd64 与 arm64 下**均成功**，Go 按 machine 自动过滤，无需删除另一架构文件 |
| arm64 产物资源 | 测试 exe machine=0xAA64，`.rsrc` 含 `RT_ICON`×7（w=16…256）、`RT_GROUP_ICON`、`RT_VERSION` |

补充发现：本机 **GNU `windres.exe` 加 `-F pe-aarch64-little` 会失败**（`'winver.h' file not found`），arm64 实际依赖 `llvm-windres` 分支。构建脚本已按 `--version` 是否含 `LLVM` 选择 `aarch64-w64-mingw32` / `pe-aarch64-little`，当前环境走通。

---

## 回归项

| 项 | 结果 |
|---|---|
| `susan.ico` 未改动 | SHA256 仍为 `09FBB9E7E3A5…`；7 帧逐帧解码尺寸正确 |
| amd64 syso / exe | 仍与 `susan.ico` 一致（沿用 r2 结论；本轮复核 7 帧尺寸未变） |
| `go build ./app/assets ./app/wintray` | 通过 |
| `go test ./app/wintray` | ok |
| 前端定向单测 `Onboarding.test.tsx -t "explains what Susan is"` | 1 passed / 38 skipped |
| `.rc` / `.iss` 引用 | `ollama.rc` 的 `1 ICON` 与 `.iss` 的 `SetupIconFile` / `WizardSmallImageFile` 均未回退 |

---

## 残留与风险

| 编号 | 级别 | 说明 |
|---|---|---|
| R1 | 已知残留（按决策保留） | 三份 ICO 全帧 alpha 均为 255，托盘/窗口图标在深色任务栏仍为白色方块 |
| R2-a | P3 | 托盘 ICO 仍含 64/128/256 三帧（规格为 5 帧），单文件 374 KB |
| R5-a | P3 | arm64 资源编译依赖 llvm-windres；若机器只有 GNU binutils windres，`-F pe-aarch64-little` 会因缺少头文件失败 |
| R3-a | P3 | `setup.bmp` 为 40 字节 BI_RGB 头，部分第三方预览器会忽略 alpha 显示白底；Inno Setup 配合 `defined` 正常 |
| R6/R7 | 按决策不处理 | 暂存区仍含 3 份报告 md；`index.html` favicon 仍为 `/vite.svg` |

## 覆盖盲区（本轮仍未覆盖）

1. 未安装 Inno Setup（无 ISCC），未实编安装包做视觉确认。
2. 未在 macOS 真机查看 Dock / 菜单栏实际效果。
3. 未用真实 app 完成 arm64 全量构建（cgo/webview 交叉编译限制），arm64 结论基于资源层 + Go 链接 + 测试 exe 资源。
4. `dist/windows-susan-app-amd64.exe` 时间戳早于本轮 tray/bmp/icns 改动，但这三者不进入 exe 资源，且 `susan.ico` 未变，故结论不受影响。
