# Feature matrix · 2026-12-13

| Capability / evidence | macOS arm64 | macOS x64, Windows & Linux x64/arm64 |
|---|---|---|
| ZIP, manifest, localization and platform paths (`build.sh`, `plugin.json`) | built and archive-checked | cross-built and archive-checked; not run natively |
| Provider registration and initialization | Go unit tests and Host Core flow passed | cross-build only |
| CMake File API, configure and target model | unit tests passed; local tool tests are opt-in | cross-build only |
| Streamed configure/build/test output, process-tree cancellation, coded localized errors, Debug default and multi-config selection | unit tests and local CMake tool tests passed | cross-build only; Windows `taskkill /T` path not run |
| C and C++ starters, target discovery and launch planning (`backend/tests/core_flow.py`) | Host Core integration passed | not run |
| Desktop installation, rendered grammars, localization UI, DAP debug and uninstall | pending | pending |

The Host Core flow exercises stdio, Core planning and decoded run/test selections. It does not automate desktop UI installation. Real LLDB DAP flow is opt-in through `LLDB_DAP`.
