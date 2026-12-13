# C/C++ Support for Lithe

简体中文 · [English](README.en.md) · [插件版本](https://github.com/Lithe-IDEA/lithe-plugin-cpp/releases) · [功能矩阵](docs/feature-matrix.md) · [0.0.1 发行说明](docs/releases/v0.0.1.md)

在 Lithe Desktop 中编辑 C/C++，发现 CMake 工程目标、运行配置、CTest 测试和 LLDB 调试目标。CMake、CTest、编译器及调试符号由用户在宿主环境配置。

## 语言服务与调试器

编辑使用 clangd，调试使用 [CodeLLDB](https://github.com/vadimcn/codelldb)。两者都先在 PATH 中查找；缺少时，插件管理里会提示安装，确认后由宿主下载清单中固定版本的官方压缩包，校验 SHA-256 后解压到宿主为本插件管理的目录，不写入插件包或应用包，卸载插件时一并删除。

| 命令 | 版本 | 提供安装的平台 |
|---|---|---|
| `clangd` | 23.1.0（[clangd/clangd](https://github.com/clangd/clangd/releases/tag/23.1.0)） | macOS arm64/x64（通用二进制）、Linux x64、Windows x64/arm64（arm64 运行 x64 版） |
| `codelldb` | 1.12.3（[vadimcn/codelldb](https://github.com/vadimcn/codelldb/releases/tag/v1.12.3)） | macOS arm64/x64、Linux x64/arm64、Windows x64 |

上游没有 Linux arm64 的 clangd 和 Windows arm64 的 CodeLLDB，这两个平台请自行安装并放到 PATH，或在设置中指定 CodeLLDB 可执行文件。

## 安装与版本

本仓库发布未签名的 0.0.1 预览版。按系统及架构选择 ZIP，在支持插件契约 v0 和清单所需能力的新版 Lithe Desktop 中选择“从磁盘安装”，并检查安装审查列出的程序与权限。已安装本地 0.1.0 开发包的用户请先卸载。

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

本地集成测试：设置 `LSP_BIN` 为 clangd 可执行文件路径并运行 `go test ./backend/internal/language -run TestCompletion`。对可用的 CMake/CTest 工程设置 `TEST_TOOL=1` 并运行 `go test ./backend/internal/cmake -run 'Test(Project|ToolIntegration)'`。该测试读取清单中 clangd 的启动参数，并按设置默认值展开。设置 `CODELLDB` 为 codelldb 可执行文件路径（解压后的 `extension/adapter/codelldb`），Host Core 测试会额外运行 DAP 启动流程。
