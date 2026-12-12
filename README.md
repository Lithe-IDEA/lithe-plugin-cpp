# C/C++ Support — 0.1.0 development build

本地开发包，未签名、未发布。请安装系统 clangd，确保 Lithe 能发现它；项目可提供 compile_commands.json。没有内置编译器或 clangd。头文件 .h 暂按 C++ 注册。 不会在运行时下载资源。

## Build

Go 1.27.4, bash, zip, unzip. Set LITHE_CORE to a clean local checkout at 7b9c5fdd20532ef0d4f6398679537efc89e58058 (contract v1, official Go SDK). Run bash build.sh. The script verifies the SDK source revision, creates a disposable Go workspace, tests and vets, and cross-builds six ZIPs under dist/. No persistent server cache is shared across worktrees. For direct tests run go work init . "$LITHE_CORE/shared/plugins/sdk/go" once in a fresh clone; then set LSP_BIN to the absolute path of clangd and run go test -count=1 -timeout 25s ./... .

## Feature matrix · 2026-12-12

| Capability / evidence | macOS arm64 | macOS x64, Windows & Linux x64/arm64 |
|---|---|---|
| ZIP, manifest, l10n, entries (build.sh, plugin.json) | checked | checked, not executed |
| Activation and setting plans (main_test.go) | passed | not run |
| Direct Apple clangd 21 C++ completion (integration_test.go) | passed | not run |
| CMake File API and target build (provider_test.go, TEST_TOOL=1) | passed | not run |
| Desktop install, grammar rendering, translation, multi-language session sharing, logs, uninstallation and read-only audit | pending | pending |
| Automatic and saved manual launch, blocked untrusted run (tests/core_flow.py) | passed via Core | not run |
| C and C++ templates, Configure, Build and CTest (features_test.go, tests/core_flow.py) | passed | not run |
| Executable filtering and target dependencies (features_test.go) | passed | not run |
| LLDB DAP stop at entry, resume and exit (tests/native_debug.py) | passed | not run |

## Project workflows

Run CMake Configure explicitly, then refresh the model. Configure creates a client-lithe codemodel v2 query under build/. Only executable targets get automatic runs. Run and debug build the selected target first. A manual launch picks an existing binary. Dependencies show direct CMake target edges. CTest needs a configured project and built tests. Only the first configuration is selected in multi-config builds. Set LLDB_DAP to the absolute lldb-dap path for the optional debug test.

## Host integration

On macOS, run python3 -B tests/core_flow.py /absolute/path/to/backend /absolute/path/to/liblithe_core.dylib from the repo or extracted package (use the script's absolute path there). Tested against desktop Core 0dfed6aecc45c9da6ae054c334afe5d33dee3496. The test copies starters to temporary workspaces and emulates desktop target selection; it exercises real SDK stdio and Core planning/decoding, not GUI installation or clicks. Use TEST_TOOL=1 and LSP_BIN together with go test -race -count=1 -timeout 155s ./... for local tools.

## Permissions and logging

project.generate provides offline starters, process.build runs user-requested project tools in trusted workspaces, debug.launch starts the configured adapter. Project tools may execute project code and use the network. Model discovery itself reads project data. The separate --build backend uses SDK litheLogging v0 for request outcomes (INFO success, ERROR failures, cancellation excluded); no private logs. Host observes language server and adapter lifecycles. Desktop log routing, cancellation cleanup, translated UI and install review still need verification.
