# Feature matrix · 2026-12-13

| Capability / evidence | macOS arm64 | macOS x64, Windows & Linux x64/arm64 |
|---|---|---|
| ZIP, manifest, localization and platform paths (`build.sh`, `plugin.json`) | built and archive-checked | cross-built and archive-checked; not run natively |
| Provider registration and initialization | Go unit tests and Host Core flow passed | cross-build only |
| CMake File API, configure and target model | unit tests passed; local tool tests are opt-in | cross-build only |
| Streamed configure/build/test output, process-tree cancellation, coded localized errors, Debug default and multi-config selection | unit tests and local CMake tool tests passed | cross-build only; Windows `taskkill /T` path not run |
| C and C++ starters, target discovery and launch planning (`backend/tests/core_flow.py`) | Host Core integration passed | not run |
| clangd 23.1.0 and CodeLLDB 1.12.3 download installers (`commandInstallers` 1) | manifest checked against the pinned schema and Core's installer rules; clangd launched with the manifest arguments (completion test); CodeLLDB stdio launch, entry stop, continue and exit passed | archive digests from the GitHub release API and clangd zip layouts read remotely; not run natively; desktop download not run |
| Desktop installation, rendered grammars, localization UI, DAP debug and uninstall | pending | pending |

The Host Core flow exercises stdio, Core planning and decoded run/test selections. It does not automate desktop UI installation. Real CodeLLDB DAP flow is opt-in through `CODELLDB`.
