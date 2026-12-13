# Feature matrix · 2026-12-13

| Capability / evidence | macOS arm64 | macOS x64, Windows & Linux x64/arm64 |
|---|---|---|
| ZIP, manifest, localization and platform paths (`build.sh`, `plugin.json`) | built and archive-checked | cross-built and archive-checked; not run natively |
| Provider registration and initialization | Go unit tests and Host Core flow passed | cross-build only |
| CMake File API, configure and target model | unit tests passed; local tool tests are opt-in | cross-build only |
| Streamed configure/build/test output, process-tree cancellation, coded localized errors, Debug default and multi-config selection | unit tests and local CMake tool tests passed | cross-build only; Windows `taskkill /T` path not run |
| C and C++ starters, target discovery and launch planning (`backend/tests/core_flow.py`) | Host Core integration passed | not run |
| clangd 23.1.0 and CodeLLDB 1.12.3 download installers (`commandInstallers` 1) | manifest checked against the pinned schema and Core's installer rules; clangd launched with the manifest arguments (completion test); CodeLLDB stdio launch, entry stop, continue and exit passed | archive digests from the GitHub release API and clangd zip layouts read remotely; not run natively; desktop download not run |
| CMake/CTest 4.2.3 and Ninja 1.13.2 (`plugin.json`, `backend/tests/build_installers.py`) | archive checks and native C/C++ starter builds, execution and CTest passed | six-target archive checks passed, native workflows pending |
| First Configure with Zig 0.15.2 (`backend/internal/cmake/toolchain.go`, `toolchain_test.go`, `workflow_test.go`) | isolated PATH with only downloaded tools passed both starters including static libraries and CTest with a warm Zig cache | macOS x64 and both Linux archives checked, native workflows pending. Windows uses LLVM-MinGW |
| Windows LLVM-MinGW UCRT 20261202 and Ninja (`toolchain_test.go`, `backend/tests/build_installers.py`) | simulated x64 and arm64 selection passed | Windows native compilation and runtime DLL discovery pending. Other hosts use Zig |
| Managed provider PATH and missing-command installation (`commandInstallers` 1) | pending unreleased Core and desktop | pending unreleased Core and desktop |
| Desktop installation, rendered grammars, localization UI, DAP debug and uninstall | pending | pending |

Host Core, pinned manifest, clangd and CodeLLDB integration results above predate the build installer changes. The unchanged SDK pin rejects the four new `buildProvider` properties in its manifest schema. All six packaged manifests passed the draft Core schema on `feat/build-command-consumers` (SHA-256 `4ef8d1d1dd9eb933c80e405a05070dd0c20895337a2261727b5310fe2f6cdc8a`). Desktop installation and logging still need verification after integration.

The Host Core flow exercises stdio, Core planning and decoded run/test selections. It does not automate desktop UI installation. Real CodeLLDB DAP flow is opt-in through `CODELLDB`.
