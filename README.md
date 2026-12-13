# C/C++ Support for Lithe

简体中文 · [English](README.en.md) · [插件版本](https://github.com/Lithe-IDEA/lithe-plugin-cpp/releases) · [功能矩阵](docs/feature-matrix.md) · [0.1.0 发行说明](docs/releases/v0.1.0.md)

在 Lithe Desktop 中编辑 C/C++，发现 CMake 工程目标、运行配置、CTest 测试和 LLDB 调试目标。源码调试需要保留调试符号。

## 构建工具（需要包含 Desktop #3041 的构建）

本分支要求 Core 在 `commandInstallers` 1 中支持 `buildProvider: true`，且桌面端将受管命令目录追加到构建提供者 PATH。SDK 固定版本不变，严格校验的旧版会拒绝此清单。在兼容宿主的插件管理中确认安装缺失工具，已有 PATH 命令优先。

| 工具 | x64 与 arm64 | 来源和命令目录 |
|---|---|---|
| CMake 和 CTest 4.2.3 | macOS、Windows、Linux（glibc 2.17+） | [scikit-build](https://pypi.org/project/cmake/4.2.3/) · `cmake/data/bin` |
| Ninja 1.13.2 | macOS、Windows、Linux | [Ninja](https://github.com/ninja-build/ninja/releases/tag/v1.13.2) · 压缩包根目录 |
| Zig 0.15.2 | macOS 12+、Linux | [ziglang](https://pypi.org/project/ziglang/0.15.2/) · `ziglang` |
| LLVM-MinGW UCRT 20261202 | Windows | [LLVM-MinGW](https://github.com/mstorsjo/llvm-mingw/releases/tag/20261202) · 版本目录下的 `bin` |

CMake 和 Zig 的 wheel 是包含原生工具的 ZIP，安装时无需运行 Python 或 pip。Kitware 的 macOS 应用包与其他平台目录不同，宿主也不支持 Zig 的 Unix tar.xz 包。SHA-256 取自 GitHub Releases 和 PyPI。宿主管理插件包外的下载目录，不能跨工作树复制已安装目录。运行 `python3 backend/tests/build_installers.py --fetch` 在临时目录下载并核验，或用 `--directory DIR` 检查保留原名的本地归档。

首次配置尊重显式生成器、工具链文件和任务 PATH。设置 CC 或 CXX 后不自动指定编译器。Unix 缺少 Make 时选用 Ninja，缺少对应原生编译器时尝试 `zig cc` 或 `zig c++`。macOS 系统命令若只是占位程序，请安装命令行工具和 Apple SDK。Windows 在 MSVC 开发环境外同时安装 Ninja 和 LLVM-MinGW 可自动选择本机目标。已有构建缓存保留原配置，切换工具请使用干净的构建目录。项目仍可能需要平台 SDK、库或部署运行时 DLL。

## 语言服务与调试器

编辑使用 clangd，调试使用 [CodeLLDB](https://github.com/vadimcn/codelldb)。两者都先在 PATH 中查找；缺少时，插件管理里会提示安装，确认后由宿主下载清单中固定版本的官方压缩包，校验 SHA-256 后解压到宿主为本插件管理的目录，不写入插件包或应用包，卸载插件时一并删除。

| 命令 | 版本 | 提供安装的平台 |
|---|---|---|
| `clangd` | 23.1.0（[clangd/clangd](https://github.com/clangd/clangd/releases/tag/23.1.0)） | macOS arm64/x64（通用二进制）、Linux x64、Windows x64/arm64（arm64 运行 x64 版） |
| `codelldb` | 1.12.3（[vadimcn/codelldb](https://github.com/vadimcn/codelldb/releases/tag/v1.12.3)） | macOS arm64/x64、Linux x64/arm64、Windows x64 |

上游没有 Linux arm64 的 clangd 和 Windows arm64 的 CodeLLDB，这两个平台请自行安装并放到 PATH，或在设置中指定 CodeLLDB 可执行文件。

## 安装与版本

本仓库发布未签名的 0.1.0 预览版。按系统及架构选择 ZIP，在支持插件契约 v0 和清单所需能力的新版 Lithe Desktop 中选择“从磁盘安装”，并检查安装审查列出的程序与权限。已安装本地 0.1.0 开发包的用户请先卸载。

运行构建任务、测试和目标程序会执行工程代码。只对可信工程授权。

插件标识：`io.github.lithe-idea.cpp-support`。最低桌面 API：0。

## C 和 C++ 工程

CMake File API 提供工程、构建目标及可执行目标。Configure 任务运行 `cmake -S . -B build` 并刷新模型。运行及调试前构建所选可执行目标；运行使用 CMake 的环境启动该程序，调试计划提供程序和参数给宿主 DAP。CTest 从已配置的 `build/` 发现并运行测试。工程根目录及构建目录使用受限文件访问；文件 API 数据限于 8 MiB。

新建工程提供离线 C 和 C++ CMake 命令行模板。

## 后端目录

`backend/cmd/backend` 注册 CMake 构建 provider（clangd 和 codelldb 由宿主按清单直接启动）；`backend/internal/cmake` 解析 File API 并生成任务和目标；`backend/internal/process` 管理子进程；`backend/internal/workspace` 限制工作区内文件读取。Go 模块独立位于 `backend/`，模板、语法和翻译分别位于 `templates/`、`grammars/` 和 `l10n/`。

## 构建、测试和复现

要求 Go 1.27.4、Git、Bash、zip 和 unzip。可选：CMake、CTest、C/C++ 编译器、clangd、codelldb。

从仓库根目录运行。先将 Core checkout 到相邻目录：

```bash
git clone https://github.com/Lithe-IDEA/Lithe-core-rust.git ../Lithe-core-rust
git -C ../Lithe-core-rust checkout --detach "$(cat core-revision)"
export LITHE_CORE="$(cd ../Lithe-core-rust && pwd)"
go test -race -count=1 -timeout 120s ./backend/...
go vet ./backend/...
bash build.sh
```

在 `go.work` 中将 SDK 替换为 Core checkout 的 `shared/plugins/sdk/go`。`build.sh` 会在临时目录自动创建工作区，所以无需预先运行 `go work init`。也可以这样显式创建工作区后执行 Go 命令：

```bash
go work init ./backend "$LITHE_CORE/shared/plugins/sdk/go"
```

Host Core 集成测试需要已编译的后端和 Core 动态库（以下库后缀以 macOS 为例）：

```bash
(cd backend && go build -o ../dist/backend ./cmd/backend)
python3 -B backend/tests/core_flow.py "$PWD/dist/backend" /absolute/path/to/liblithe_core.dylib
```

本地集成测试：设置 `LSP_BIN` 为 clangd 可执行文件路径并运行 `go test ./backend/internal/language -run TestCompletion`。对可用的 CMake/CTest 工程设置 `TEST_TOOL=1` 并运行 `go test ./backend/internal/cmake -run 'Test(Starters|ToolIntegration)'`。该测试读取清单中 clangd 的启动参数，并按设置默认值展开。设置 `CODELLDB` 为 codelldb 可执行文件路径（解压后的 `extension/adapter/codelldb`），Host Core 测试会额外运行 DAP 启动流程。
