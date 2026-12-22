# Build and start Susan / 构建并启动 Susan

**English**

Susan has two programs:

- **CLI** — `susan` (Windows: `susan.exe`). Starts the local server and the terminal chat.
- **Desktop** — the windowed app. Supported on Windows and macOS.

Run every command from the repository root.

The server listens on `http://127.0.0.1:14343`. Override it with `SUSAN_HOST` (for example `127.0.0.1:11435`).

**中文**

Susan 有两个程序：

- **命令行（CLI）** — `susan`（Windows 上为 `susan.exe`）。启动本地服务和终端对话。
- **桌面端（Desktop）** — 带窗口的应用。支持 Windows 和 macOS。

所有命令都在仓库根目录执行。

服务默认监听 `http://127.0.0.1:14343`。可用环境变量 `SUSAN_HOST` 修改（例如 `127.0.0.1:11435`）。

## Prerequisites / 前置条件

**English**

- [Go](https://go.dev/doc/install)
- [CMake](https://cmake.org/download/) 3.24 or newer
- A C/C++ compiler: Visual Studio 2022 with the **Desktop development with C++** workload on Windows, Clang on macOS, or GCC/Clang on Linux
- [Ninja](https://github.com/ninja-build/ninja/releases) on `PATH` (recommended on Windows)

Desktop builds also need [Node.js](https://nodejs.org/) and npm.

For Windows installer packaging, [Inno Setup](https://jrsoftware.org/isdl.php) is required. The build script searches `C:\Program Files*\Inno Setup*\` by default. To use a custom installation location, set the `INNO_SETUP_DIR` environment variable to the directory containing `ISCC.exe`. If `INNO_SETUP_DIR` is set to an empty string, the default search is skipped.

On Windows, open **Developer PowerShell for VS 2022** (or another shell where `cl.exe` is on `PATH`) before the CMake build.

**中文**

- [Go](https://go.dev/doc/install)
- [CMake](https://cmake.org/download/) 3.24 或更高版本
- C/C++ 编译器：Windows 上安装 Visual Studio 2022，并勾选 **使用 C++ 的桌面开发** 工作负载；macOS 使用 Clang；Linux 使用 GCC 或 Clang
- 将 [Ninja](https://github.com/ninja-build/ninja/releases) 加入 `PATH`（Windows 上建议安装）

构建桌面端还需要 [Node.js](https://nodejs.org/) 和 npm。

Windows 安装包打包需要 [Inno Setup](https://jrsoftware.org/isdl.php)。构建脚本默认搜索 `C:\Program Files*\Inno Setup*\`。如需使用自定义安装位置，请将 `INNO_SETUP_DIR` 环境变量设置为包含 `ISCC.exe` 的目录。如果 `INNO_SETUP_DIR` 设置为空字符串，则跳过默认搜索。

在 Windows 上，进行 CMake 构建前请打开 **Developer PowerShell for VS 2022**（或任何能找到 `cl.exe` 的终端）。

## CLI / 命令行

### Full build / 完整构建

**English**

This compiles the native inference libraries and the Go binary. A fresh checkout needs this build before models can run. On macOS arm64 it builds Metal. On other platforms it builds CPU inference unless you pass GPU backends.

**中文**

这一步会编译原生推理库和 Go 可执行文件。新检出的代码必须先完成这次构建，模型才能运行。macOS arm64 默认构建 Metal。其他平台默认构建 CPU 推理，除非另行指定 GPU 后端。

Windows (PowerShell)：

```powershell
cmake -B build -G Ninja .
cmake --build build --parallel 8
```

**English:** The binary is `susan.exe` in the repository root. Native libraries land in `build\lib\ollama`.

**中文：** 可执行文件是仓库根目录下的 `susan.exe`。原生库位于 `build\lib\ollama`。

macOS and Linux / macOS 与 Linux：

```sh
cmake -B build .
cmake --build build --parallel 8
```

**English:** The binary is `./susan`. Native libraries land in `build/lib/ollama`.

**中文：** 可执行文件是 `./susan`。原生库位于 `build/lib/ollama`。

**English:** Optional GPU backends (every platform except the default macOS arm64 Metal build). Supported values: `cuda_v12`, `cuda_v13`, `rocm_v7_1`, `rocm_v7_2`, `vulkan`, `cuda_jetpack5`, `cuda_jetpack6`.

**中文：** 可选 GPU 后端（除 macOS arm64 默认的 Metal 构建之外）。支持的值：`cuda_v12`、`cuda_v13`、`rocm_v7_1`、`rocm_v7_2`、`vulkan`、`cuda_jetpack5`、`cuda_jetpack6`。

```sh
cmake -B build . -DOLLAMA_LLAMA_BACKENDS="cuda_v13;vulkan"
cmake --build build --parallel 8
```

### Quick Go rebuild / 仅重新编译 Go

**English**

Use this only when a native payload from a previous full build is already present.

**中文**

仅在之前的完整构建已经生成原生库时使用。

Windows：

```powershell
go build -o susan.exe .
```

macOS and Linux / macOS 与 Linux：

```sh
go build -o susan .
```

### Start the CLI / 启动命令行

**English:** `serve` and `start` are the same command. Leave that terminal open.

**中文：** `serve` 和 `start` 是同一条命令。请保持该终端窗口不要关闭。

Windows：

```powershell
.\susan.exe serve
```

macOS and Linux / macOS 与 Linux：

```sh
./susan serve
```

**English:** In another terminal, `susan` with no arguments opens the interactive terminal. `run` starts a chat with a model and starts the server if it is not already running.

**中文：** 在另一个终端中，不带参数的 `susan` 会打开交互式终端。`run` 会与指定模型对话；如果服务尚未运行，它会先启动服务。

```powershell
.\susan.exe
.\susan.exe run gemma4
.\susan.exe list
```

**English:** Check the server.

**中文：** 检查服务是否已启动。

```powershell
Invoke-WebRequest http://127.0.0.1:14343/api/version
```

## Desktop / 桌面端

**English**

The desktop app is Windows and macOS only. Build and start the CLI first so the native libraries exist under `build/lib/ollama`.

**中文**

桌面端仅支持 Windows 和 macOS。请先构建并准备好命令行，使原生库位于 `build/lib/ollama`。

### Run from source / 从源码运行

**English:** Install the UI once, then generate the embedded assets and start the window. On Windows, `go run` prints to the current terminal and opens the Susan window.

**中文：** 先安装一次界面依赖，再生成嵌入资源并打开窗口。在 Windows 上，`go run` 会在当前终端输出日志，并打开 Susan 窗口。

```sh
cd app/ui/app
npm install
npm run build
cd ../../..
go generate ./app/ui
go run ./app/cmd/app
```

**English:** UI hot reload uses two terminals. `-dev` loads the UI from `http://localhost:5173`.

**中文：** 界面热重载需要两个终端。`-dev` 会从 `http://localhost:5173` 加载界面。

Terminal 1 / 终端 1：

```sh
cd app/ui/app
npm run dev
```

Terminal 2 / 终端 2：

```sh
go generate ./app/ui
```

Windows：

```powershell
$env:SUSAN_DEBUG = "1"
go run ./app/cmd/app -dev
```

macOS：

```sh
SUSAN_DEBUG=1 go run ./app/cmd/app -dev
```

### Windows installer-style build / Windows 安装包式构建

**English**

This builds the CLI, the desktop executable, and the installer. It needs Node.js, the Visual Studio C++ tools, and [Inno Setup](https://jrsoftware.org/isinfo.php).

**中文**

这一步会构建命令行、桌面可执行文件和安装包。需要 Node.js、Visual Studio C++ 工具，以及 [Inno Setup](https://jrsoftware.org/isinfo.php)。

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build_windows.ps1
```

**English:** To build only the desktop executable after the UI tools are installed, then start the amd64 result:

**中文：** 界面工具安装完成后，可以只构建桌面可执行文件，然后启动 amd64 产物：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build_windows.ps1 app
.\dist\windows-susan-app-amd64.exe
```

### macOS app bundle / macOS 应用包

**English:** Build the app bundle, then open it.

**中文：** 构建应用包，然后打开它。

```sh
./scripts/build_darwin.sh
open dist/Susan.app
```

## Release packaging script targets / 发布打包脚本的构建目标

**English**

`scripts/build_windows.ps1` with no arguments builds CPU and detected GPU backends, the CLI, the desktop app, and the installer. Pass a function name to run one step, for example `ollama` (CLI only) or `app` (desktop only).

**中文**

不带参数运行 `scripts/build_windows.ps1` 时，会构建 CPU 以及检测到的 GPU 后端、命令行、桌面应用和安装包。传入函数名可以只执行一步，例如 `ollama`（仅命令行）或 `app`（仅桌面端）。
