# Susan Logo / 图标改动验收测试报告（复检）

- 日期：2026-12-21
- 范围：对当前**暂存区（staged）**全部 logo 相关改动做复检
- 测试人：AI 辅助验收（sandbox 内执行）
- 环境：Windows；PowerShell 5；Go 工具链；Python 3.14 + Pillow 13.0.0；windres（MSYS2 clang64）
- 被测改动：`git diff --cached --stat` 共 23 个文件
- 备注：本报告供 review 使用，**建议不要随本次改动一起提交**

---

## 验收结论

**结论：通过（有条件）。**

图标链路的核心环节已在 sandbox 内端到端验证通过：

`main.ico/update.ico` → `app/assets/*.ico`、`setup.bmp` → `ollama.rc (ICON)` → `windres` → `resource_windows_amd64.syso` → `dist/windows-susan-app-amd64.exe` 的 `RT_ICON` 资源，
**7 帧尺寸、位深与 `susan.ico` 完全一致**；Go 侧 `embed`、前端 `/susan.png`、`/hello.png` 引用、安装器静态配置均正确。

不通过项集中在**透明通道与托盘尺寸规格**（不影响功能，影响观感与规范一致性），见「问题与风险」R1–R7。

---

## 记录表

| 编号 | 检查项 | 结果 | 证据 |
|---|---|---|---|
| A1 | `main.ico` → `app/assets/susan.ico` | 通过 | SHA256 双方一致 `09fbb9e7e3a5b5c6…`，372,526 B |
| A2 | `main.ico` → `app/assets/susan_tray.ico` | 通过（规格偏差见 R2） | 与 `susan.ico` 字节完全相同 |
| A3 | `update.ico` → `app/assets/susan_tray_upgrade.ico` | 通过 | SHA256 `9d121ed7cd96cf51…`，与 main 不同 |
| A4 | ICO 帧结构 | 通过 | 三份 ICO 均 7 帧：16/24/32/48/64/128/256，全部 32bpp DIB |
| A5 | ICO 透明通道 | **不通过**（R1） | 7 帧 alpha 均为 `min=max=255`，透明像素占比 0.0 |
| A6 | `setup.bmp` 规格与来源 | 通过（alpha 见 R3） | 256×256、32bpp、DIB 头 40 字节（BI_RGB）、262,198 B；与 `main.bmp` 缩放至 256 后逐像素差 `None` |
| A7 | `hello.png` | 通过 | 1024×1024 RGBA，455,071 B；与 `hello.bmp` 逐像素一致 |
| A8 | `susan.png` | 通过 | 与 `hello.png` 字节完全相同（`0b74e94f…`） |
| A9 | `app/ollama.rc` | 通过 | 含 `1 ICON "assets\\susan.ico"`；VERSIONINFO 完整保留（FileDescription/InternalName/ProductName=Susan） |
| A10 | `resource_windows_amd64.syso` | 通过 | 373,912 B，machine=0x8664；7×RT_ICON 尺寸 1128/2440/4264/9640/16936/67624/270376 与 ICO 帧逐一相等；另有 RT_GROUP_ICON(104 B)、RT_VERSION(428 B)；按序核对 DIB 头宽度 16→256 全部匹配 |
| A11 | 已构建 exe 资源 | 通过 | `dist/windows-susan-app-amd64.exe`：PE32+、subsystem=GUI(2)；`.rsrc` 内 7×RT_ICON（w=16/24/32/48/64/128/256，bpp=32）尺寸与 `susan.ico` 完全一致 |
| A12 | `scripts/build_windows.ps1` | 通过 | PowerShell Parser 语法检查无错误；`buildApp` 中先调 `compileAppResources`，产物 `app/cmd/app/resource_windows_${arch}.syso`；arm64 追加 `-F pe-aarch64-little` |
| A13 | `.syso` 不入库 | 通过 | `app/.gitignore` 新增 `cmd/app/*.syso`；`git check-ignore` 命中 `app.syso`、`resource_windows_amd64.syso`、`ollama.syso`；`git ls-files` 无 syso |
| A14 | Go 构建与单测 | 通过 | `go list` 显示 `embed=[susan.ico susan_tray.ico susan_tray_upgrade.ico]`；`go build ./app/assets ./app/wintray` 成功；`go test ./app/wintray` ok 0.54s（`app/assets` 无测试文件） |
| A15 | 前端引用 | 通过 | `Logo.tsx` → `src="/susan.png"`（含 `object-contain`）；`Onboarding.tsx` → `src="/hello.png"`；全仓无 `susan.svg` 引用 |
| A16 | 前端单测 | 通过 | `vitest run src/components/Onboarding.test.tsx -t "explains what Susan is"`：1 passed / 38 skipped |
| A17 | 安装器静态配置 | 通过 | `SetupIconFile={#MyIcon}`（= `.\assets\susan.ico`）、`WizardSmallImageFile=.\assets\setup.bmp`、3 处 `IconFilename={app}\susan.ico` |
| A18 | macOS 资源 | 通过（圆角见 R4） | 8 个 template PNG（16/32、透明占比 0.84–0.93）；`icon.icns` 含 icp4–ic10（16→1024），声明长度=实际 769,549 B；`Info.plist` `CFBundleIconFile=icon.icns`；`app_darwin.m` 以 `"susan"` 为基数按 `Update`/`Dark` 拼接，与文件名一致 |
| A19 | backlog 0022 | 通过（文档） | 描述与实现一致（`compileAppResources`、带 `windows_${arch}` 后缀、不提交 syso），状态仍为「否」 |
| A20 | 工作区状态 | 通过 | 所有改动均已 staged（`git diff` 为空）；无未跟踪 `.syso` |

---

## 问题与风险

### R1（P2）图标实际无透明像素
- 证据：三份 ICO 全帧 `alpha min=max=255`；`setup.bmp`、`hello.png`、`susan.png`、`icon.icns` 同样全不透明。
- 影响：托盘/窗口图标在深色任务栏上呈**白色方块**；Dock 图标为白底方形。原始需求中「32 位带透明」未真正满足。
- 原因：源图为白底 RGB（`logo-review/*.bmp|ico` alpha 全 255），转换过程未做抠图。
- 建议：若需真透明，对源图做白底→alpha 抠除后重新生成 ICO/BMP/ICNS。

### R2（P2）托盘 ICO 尺寸与规格不符
- 规格：16、20、24、32、48；实际：16、24、32、48、64、128、256（缺 20，多 64/128/256）。
- 另：`susan_tray.ico` 与 `susan.ico` 字节完全相同，两份各 372,526 B，embed 总计约 1.09 MB。
- 影响：功能无影响；有可忽略的体积与规范偏差。

### R3（P3）`setup.bmp` 无 alpha 掩码
- 证据：DIB 头 40 字节 + `BI_RGB`，无 V4/V5 alpha mask；alpha 字节全 255。
- 影响：Inno Setup 若按 alpha 合成则不生效；当前白底在 modern 向导白底区域视觉可接受。

### R4（P3）macOS 图标缺圆角规范
- `icon.icns` 各层 alpha 全 255，非 macOS Big Sur 之后常见的圆角透明外形；Dock 中显示为方形白底图。

### R5（P3）arm64 资源编译未验证
- `findWindowsResourceCompiler` 在 arm64 下优先找 `aarch64-w64-mingw32-windres.exe`，找不到会回退通用 `windres.exe` 且仍不加 `-F`，可能产出架构不匹配的目标文件，导致 arm64 链接失败。

### R6（P3）暂存区包含历史验收报告
- `test/reports/acceptance-report-logo-2026-12-11.md`、`acceptance-report-logo-2026-12-21.md` 均为 staged 新增；后者正文自述「不作为仓库提交内容」。

### R7（P3）窗口 favicon 未替换
- `app/ui/app/index.html` 仍 `<link rel="icon" ... href="/vite.svg">`，与本次 logo 无关，但页签图标不是 Susan。

---

## 覆盖盲区（本轮未执行）

1. 未实际运行 Inno Setup 打安装包（仅静态核对 `ollama.iss`）——安装向导小图与快捷方式图标未做视觉确认。
2. 未在 macOS 真机运行（icns / 菜单栏仅静态核对）。
3. 未实编 arm64 资源与 exe。
4. 未执行前端 `npm run build`（仅跑了定向单测与引用核查）。
5. 未进入「有可用更新」状态，托盘 upgrade 图标的运行态切换未肉眼确认（更新检查仍指向 ollama.com，见 backlog 0002）。

---

## 复现方式（关键命令）

```powershell
# 1. 源图与落盘文件哈希/帧结构/alpha
#    ICO alpha 全部 255；setup.bmp 256x256 32bpp BI_RGB
python C:\Users\alber\AppData\Local\Temp\susan_acceptance_assets.py

# 2. 源 ICS/syso/exe 资源解析
python C:\Users\alber\AppData\Local\Temp\susan_acceptance_syso4.py
python C:\Users\alber\AppData\Local\Temp\susan_acceptance_exe.py

# 3. 构建脚本语法
[System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path scripts\build_windows.ps1), [ref]$null, [ref]$errs)

# 4. Go 侧
go list -f "{{.EmbedFiles}}" ./app/assets
go build ./app/assets ./app/wintray
go test ./app/wintray

# 5. 前端定向单测
npm --prefix app\ui\app test -- --run src/components/Onboarding.test.tsx -t "explains what Susan is"
```

> 环境提示：本机 `python` 默认解析到 LibreOffice 自带 3.13（无 Pillow），验收脚本改用
> `C:\Users\alber\AppData\Local\Programs\Python\Python314\python.exe` 执行。
