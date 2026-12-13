# C/C++ Support for Lithe

[简体中文](README.md) · English · [Releases](https://github.com/Lithe-IDEA/lithe-plugin-cpp/releases) · [Feature matrix](docs/feature-matrix.md) · [v0.1.0 notes](docs/releases/v0.1.0.md)

Edit C/C++ in Lithe Desktop and discover CMake targets, run configurations, CTest tests and LLDB debug targets. Keep debug symbols in your build for source debugging.

## Build tools (requires a build containing Desktop #3041)

This branch requires a Core that accepts `buildProvider: true` on `commandInstallers` 1 and a desktop that appends managed command directories to the provider PATH. The SDK pin stays unchanged. Older strict validators reject this manifest. On a compatible host, confirm missing tools in plugin management. Existing PATH commands take precedence.

| Tools | x64 and arm64 | Source and command directory |
|---|---|---|
| CMake and CTest 4.2.3 | macOS, Windows, Linux (glibc 2.17+) | [scikit-build](https://pypi.org/project/cmake/4.2.3/) · `cmake/data/bin` |
| Ninja 1.13.2 | macOS, Windows, Linux | [Ninja](https://github.com/ninja-build/ninja/releases/tag/v1.13.2) · archive root |
| Zig 0.15.2 | macOS 12+, Linux | [ziglang](https://pypi.org/project/ziglang/0.15.2/) · `ziglang` |
| LLVM-MinGW UCRT 20261202 | Windows | [LLVM-MinGW](https://github.com/mstorsjo/llvm-mingw/releases/tag/20261202) · `bin` below the versioned root |

CMake and Zig wheels are ZIPs containing native tools. No pip or Python runs during installation. Kitware's macOS app layout differs from its other archives, and Zig's Unix tar.xz format is unsupported. GitHub Releases and PyPI provide the SHA-256 pins. The host owns downloads outside the plugin. Never copy installed tool directories across worktrees. Run `python3 backend/tests/build_installers.py --fetch` for a temporary download audit or pass `--directory DIR` for existing archives with their original names.

On first Configure, keep any explicit generator, toolchain file or task PATH. CC or CXX disables automatic compiler selection. Unix uses Ninja if Make is missing and tries `zig cc` or `zig c++` for missing native drivers. On macOS, install Command Line Tools and the Apple SDK if the system commands are stubs. On Windows, install both Ninja and LLVM-MinGW for automatic native target selection outside an MSVC shell. A cached build keeps its configuration. To switch tools, configure in a clean build directory. Projects may still require platform SDKs, libraries or deployment of runtime DLLs.

## Language server and debugger

Editing uses clangd and debugging uses [CodeLLDB](https://github.com/vadimcn/codelldb). Both are looked up on PATH first. When one is missing, plugin management offers to install it. After you confirm, the host downloads the official archive pinned in the manifest, checks its SHA-256 and extracts it into a directory the host manages for this plugin, never into the plugin package or the app bundle; the directory is removed with the plugin.

| Command | Version | Platforms offered |
|---|---|---|
| `clangd` | 23.1.0 ([clangd/clangd](https://github.com/clangd/clangd/releases/tag/23.1.0)) | macOS arm64/x64 (universal binary), Linux x64, Windows x64/arm64 (arm64 runs the x64 build) |
| `codelldb` | 1.12.3 ([vadimcn/codelldb](https://github.com/vadimcn/codelldb/releases/tag/v1.12.3)) | macOS arm64/x64, Linux x64/arm64, Windows x64 |

Upstream publishes no clangd for Linux arm64 and no CodeLLDB for Windows arm64. On those platforms, put them on PATH yourself, or choose the CodeLLDB executable in settings.

## Install and compatibility

This repository publishes unsigned v0.1.0 previews. Choose a ZIP for your OS and architecture, then use Install from Disk in a recent Lithe Desktop supporting plugin contract v0 and the manifest's required capabilities. Review the programs and permissions in the install review. Uninstall any locally built 0.1.0 package first.

Build tasks, tests and run targets execute project code. Only grant execution permission to trusted projects.

Plugin ID: `io.github.lithe-idea.cpp-support`. Minimum desktop API: 0.

## C and C++ projects

The CMake File API provides project, build target and executable target models. The Configure task runs `cmake -S . -B build` and refreshes the model. Run and debug first build the selected executable target. Run uses the configured CMake environment; the debug plan passes the program and arguments to the host DAP. CTest discovers and runs tests from the configured `build/` directory. Workspace and build data use confined file access, with an 8 MiB limit for File API documents.

New Project offers offline C and C++ CMake CLI starters.

## Backend layout

`backend/cmd/backend` registers the CMake build provider; the host starts clangd and codelldb from the manifest. `backend/internal/cmake` parses the File API and creates tasks and targets. `backend/internal/process` manages child processes; `backend/internal/workspace` confines workspace file reads. The Go module is isolated under `backend/`; templates, grammars and localization live in `templates/`, `grammars/` and `l10n/`.

## Build, test and reproduce

Requires Go 1.27.4, Git, Bash, zip and unzip. Optional: CMake, CTest, a C/C++ compiler, clangd and codelldb.

Run from the repository root. Check out Core to a sibling directory first:

```bash
git clone https://github.com/Lithe-IDEA/Lithe-core-rust.git ../Lithe-core-rust
git -C ../Lithe-core-rust checkout --detach "$(cat core-revision)"
export LITHE_CORE="$(cd ../Lithe-core-rust && pwd)"
go test -race -count=1 -timeout 120s ./backend/...
go vet ./backend/...
bash build.sh
```

Use the Core checkout's `shared/plugins/sdk/go` in `go.work`. `build.sh` creates a temporary workspace, so `go work init` is not needed beforehand. To create it explicitly for Go commands:

```bash
go work init ./backend "$LITHE_CORE/shared/plugins/sdk/go"
```

Host Core integration needs a built backend executable and Core shared library (the suffix below is for macOS):

```bash
(cd backend && go build -o ../dist/backend ./cmd/backend)
python3 -B backend/tests/core_flow.py "$PWD/dist/backend" /absolute/path/to/liblithe_core.dylib
```

For local integration tests, set `LSP_BIN` to clangd and run `go test ./backend/internal/language -run TestCompletion`. Set `TEST_TOOL=1` for a configured CMake/CTest project, then run `go test ./backend/internal/cmake -run 'Test(Starters|ToolIntegration)'`. The test reads clangd's arguments from the manifest and expands them with the settings' defaults. Set `CODELLDB` to the codelldb executable (`extension/adapter/codelldb` of the extracted archive) to include the DAP launch flow in the Host Core test.
