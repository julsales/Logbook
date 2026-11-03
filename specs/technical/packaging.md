# Technical Contract — Packaging and Releases

- Linux ships as `Logbook-<version>-x86_64.AppImage`; KDE Plasma is a primary Linux desktop target and portal integration should remain functional.
- Windows ships as `Logbook-<version>-amd64-installer.exe` via Wails NSIS.
- Pull requests build/smoke packaging artifacts on the relevant platform/distro lanes.
- PR Windows builds run packaging and smoke checks and upload the NSIS installer for one day to support manual testing; the standalone executable is not uploaded. Version-tag releases keep their installer/executable uploads and default retention.
- PR AppImages expire after one day; their uploads remain required for downstream distro smoke jobs. Release uploads keep the release retention policy.
- CI cancels superseded runs for the same PR. A trusted cleanup workflow deletes CI artifacts for closed/merged PRs, preserves open-PR artifacts and release artifacts/assets, and does not execute PR code. Artifacts uploaded after close-time cleanup are bounded by the one-day PR retention.
- Ordinary pushes/merges to `main` do not create user-facing releases.
- Stable/prerelease GitHub Releases are created from version tags whose version matches `wails.json`.
- Release artifacts include checksums according to the release workflow.
- Packaging scripts/build metadata are development/release infrastructure, not runtime dependencies users must install manually.
- Ordinary local builds use the committed Wails bindings and do not rewrite `frontend/wailsjs/` or synchronize `go.mod`; binding regeneration is an explicit step after exported Wails methods change.
