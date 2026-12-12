# C/C++ Support for Lithe

[简体中文](README.md) · English · [Releases](https://github.com/Lithe-IDEA/lithe-plugin-cpp/releases) · [Feature matrix](docs/feature-matrix.md) · [v0.0.1 notes](docs/releases/v0.0.1.md)

Edit C/C++ in Lithe Desktop and discover CMake targets, run configurations, CTest tests and LLDB debug targets. Configure CMake, CTest, LLDB DAP, compilers and debug symbols in the host environment.

## Install and compatibility

This repository publishes unsigned v0.0.1 previews. Choose a ZIP for your OS and architecture, then use Install from Disk in a recent Lithe Desktop supporting plugin contract v0 and the manifest's required capabilities. Review the programs and permissions in the install review. Uninstall any locally built 0.1.0 package first.

Build tasks, tests and run targets execute project code. Only grant execution permission to trusted projects.

Plugin ID: `io.github.lithe-idea.cpp-support`. Minimum desktop API: 0.

## C and C++ projects

The CMake File API provides project, build target and executable target models. The Configure task runs `cmake -S . -B build` and refreshes the model. Run and debug first build the selected executable target. Run uses the configured CMake environment; the debug plan passes the program and arguments to the host DAP. CTest discovers and runs tests from the configured `build/` directory. Workspace and build data use confined file access, with an 8 MiB limit for File API documents.

New Project offers offline C and C++ CMake CLI starters.

## Backend layout

`backend/cmd/backend` selects the protocol mode and registers providers. `backend/internal/cmake` parses the File API and creates tasks and targets. `backend/internal/process` manages child processes; `backend/internal/workspace` confines workspace file reads. The Go module is isolated under `backend/`; templates, grammars and localization live in `templates/`, `grammars/` and `l10n/`.

## Build, test and reproduce

Requires Go 1.27.4, Git, Bash, zip and unzip. Optional: CMake, CTest, a C/C++ compiler, clangd and lldb-dap.

Run from the repository root. Check out Core to a sibling directory first:

```bash
git clone https://github.com/Lithe-IDEA/Lithe-core-rust.git ../Lithe-core-rust
git -C ../Lithe-core-rust checkout --detach 7b9c5fdd20532ef0d4f6398679537efc89e58058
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

For local integration tests, set `LSP_BIN` to clangd and run `go test ./backend/internal/language -run TestCompletion`. Set `TEST_TOOL=1` for a configured CMake/CTest project, then run `go test ./backend/internal/cmake -run 'Test(Project|ToolIntegration)'`. Set `LLDB_DAP` to the lldb-dap executable to include the DAP launch flow in the Host Core test.
