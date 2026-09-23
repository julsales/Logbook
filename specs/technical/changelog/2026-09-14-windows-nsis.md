# 2026-09-14 — Windows NSIS CI; model pull on both OS lanes

**Decision:** Pull requests build and smoke the Wails NSIS installer the same way they smoke the Linux AppImage. Linux and Windows CGO jobs both run `scripts/test-model-pull.sh` against a 127.0.0.1 Ollama stub. Version tags attach both the AppImage and `Logbook-<version>-amd64-installer.exe` to the GitHub Release.

**Impact:** [[Projects/Logbook/specs/technical/consolidated|Technical Spec]], [[Projects/Logbook/README|README]], CI and Release workflows

**Status:** decided
