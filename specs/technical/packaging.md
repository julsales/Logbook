# Technical Contract — Packaging and Releases

- Linux ships as `Logbook-<version>-x86_64.AppImage`; KDE Plasma is a primary Linux desktop target and portal integration should remain functional.
- Windows ships as `Logbook-<version>-amd64-installer.exe` via Wails NSIS.
- Pull requests build/smoke packaging artifacts on the relevant platform/distro lanes.
- Ordinary pushes/merges to `main` do not create user-facing releases.
- Stable/prerelease GitHub Releases are created from version tags whose version matches `wails.json`.
- Release artifacts include checksums according to the release workflow.
- Packaging scripts/build metadata are development/release infrastructure, not runtime dependencies users must install manually.
- Ordinary local builds use the committed Wails bindings and do not rewrite `frontend/wailsjs/` or synchronize `go.mod`; binding regeneration is an explicit step after exported Wails methods change.
