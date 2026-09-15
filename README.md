# Logbook

Your paperlike study log. Import notes, keep them editable as Markdown, and turn them into local-first study loops.

Logbook is a **desktop app** (Wails v2) with a Go backend, React/TypeScript frontend, Tailwind UI, and SQLite for app-managed state. Note bodies live as Markdown files; SQLite owns indexes, tags, imports, exports, and future review/FSRS state.

## Status

| Phase | Goal | Status |
| --- | --- | --- |
| **1 — Local Note Foundation** | Workspace, notes, import, editor, tags, export, review schema | **Hardening** |
| **2 — Flashcards + FSRS** | Editable cards, due queue, review, basic quiz | **Complete** |
| **3 — Local AI** | Ollama, summaries, note-scoped AI actions | **Complete** |
| **4 — Note-specific chat** | CAG side chat (Ask / Explain / Socratic) | **In progress** |
| **5 — General RAG** | Cross-note retrieval and expansion | Planned |

Agent and product rules: [`AGENTS.md`](./AGENTS.md). Specs live under [`specs/`](./specs/). Design tokens: [`DESIGN.md`](./DESIGN.md).

## Prerequisites

- Go 1.26 (see `go.mod`)
- Node.js 20+ (frontend)
- On Windows: WebView2 runtime (usually present on modern Windows)

SQLite: with CGO available Logbook uses `go-sqlite3`; with `CGO_ENABLED=0` it falls back to pure Go `modernc.org/sqlite`.

## One-command setup + run

Bootstrap the toolchain, build, and launch the app:

```bash
# Linux (apt/dnf/pacman; installs Go, GTK3/WebKit2GTK dev packages, Node via nvm)
./install.sh
```

```powershell
# Windows (winget; installs Go, Node.js LTS, and the WebView2 runtime)
.\install.ps1
```

Both scripts are idempotent. Pass `--no-run` / `-NoRun` to build without
launching, and `--clean` / `-Clean` to wipe build artifacts first. The Windows
script builds the pure-Go SQLite fallback (`CGO_ENABLED=0`) so no MinGW
toolchain is needed.

## Develop

```bash
# Install the exact dependency graph from package-lock.json
cd frontend && npm ci && cd ..

# Live reload (backend + Vite)
go tool wails dev -nosyncgomod
```

Browser-only frontend iteration (no Go bindings at runtime unless the Wails dev server is up):

```bash
cd frontend && npm run dev
```

## Test

CI runs Linux pure-Go tests, a **Linux CGO path/SQLite lane** (mirrors Windows),
and a Windows path/SQLite lane on every push and pull request. Both CGO lanes
run `scripts/test-model-pull.sh` (loopback Ollama `/api/pull`, no real weights).
Pull requests also build `Logbook-x86_64.AppImage` and the Windows NSIS
installer. Pushes to `main` do **not** publish installers.

```bash
# Go
go test ./...
go vet ./...

# Frontend
cd frontend
npm run typecheck
npm run test

# Linux packaging sources (desktop file, AppStream, KDE portal hook)
scripts/check-linux-packaging-sources.sh
scripts/check-windows-packaging-sources.sh

# Model pull against a loopback Ollama stub (Linux and Windows CI)
scripts/test-model-pull.sh
```

## Build

```bash
# Linux (Ubuntu 24.04+ ships WebKit2GTK 4.1)
go tool wails build -skipbindings -nosyncgomod -tags webkit2_41

# Windows
go tool wails build -skipbindings -nosyncgomod
```

For setup + build + run in one step, use `./install.sh` (Linux) or
`.\install.ps1` (Windows). Artifacts land under `build/bin/`.

### Linux AppImage

The Linux deliverable is `Logbook-x86_64.AppImage`. Package it on Ubuntu 22.04
(glibc 2.35) so the same file runs on current Ubuntu, Debian, Fedora, Arch,
openSUSE Tumbleweed, Kubuntu, and KDE neon:

```bash
scripts/package-linux-appimage.sh
scripts/smoke-linux-appimage.sh
```

Or via Docker (not required for end users):

```bash
docker build -f Dockerfile.appimage -t logbook-appimage .
docker run --rm -e APPIMAGE_EXTRACT_AND_RUN=1 -v "$PWD/build/bin:/src/build/bin" logbook-appimage
```

KDE Plasma is the primary desktop: the AppImage sets `GTK_USE_PORTAL=1` so file
dialogs go through `xdg-desktop-portal-kde`. If FUSE is unavailable (some
corporate kernels, or `extract` from a file manager), run with
`APPIMAGE_EXTRACT_AND_RUN=1`.

Host WebKit2GTK 4.1 is bundled into the AppImage. Distros still on WebKit 4.0
only (stock Ubuntu 20.04) are not supported. openSUSE Leap 15.x may fail the
glibc 2.35 ceiling; Tumbleweed is the openSUSE target.

### Windows NSIS

On Windows, Wails produces `logbook.exe` and `logbook-amd64-installer.exe`:

```bash
go tool wails build -skipbindings -nosyncgomod -nsis
scripts/smoke-windows-exe.sh
```

The installer bootstraps WebView2. Pull-request CI smokes the exe with
`LOGBOOK_PACKAGING_SMOKE=1` (no GUI).

### Stable releases

Users download versioned builds from GitHub Releases, not from CI artifacts.
CI artifacts expire and are tied to a commit; a release is a `vMAJOR.MINOR.PATCH`
tag whose `MAJOR.MINOR.PATCH` matches `info.productVersion` in `wails.json`.

```bash
# 1. Bump info.productVersion in wails.json (and commit that change)
# 2. Tag the commit you want to ship
git tag v0.1.0
git push origin v0.1.0
```

The **Release** workflow publishes `Logbook-0.1.0-x86_64.AppImage` and
`Logbook-0.1.0-amd64-installer.exe` plus SHA-256 checksums. A tag with a suffix
(`v0.1.0-rc.1`) is marked as a prerelease. Do not expect a new downloadable
version on every merge to `main`.

## Wails bindings

After changing exported methods on `App` in Go, regenerate frontend bindings:

```bash
go tool wails generate module
```

The Wails CLI version is pinned in `go.mod`; using `go tool wails` avoids
depending on a globally installed version. Binding generation updates
`frontend/wailsjs/` so TypeScript stays aligned with the backend API.
Regular builds skip that generation and Go module syncing so they do not
leave generated bindings or `go.mod` modified in the working tree.

## Repository layout

```
app.go, main.go, wails.json   Wails entry (thin App bindings)
internal/                     Domain packages (notes, tags, workspace, ingest, export, platform, …)
migrations/sqlite/            Schema migrations
frontend/                     React + Vite + Tailwind
specs/                        Product, technical, and phase agent specs
tests/integration/            Integration / e2e tests (growing)
```

## Import notes

- **Obsidian / Markdown folders:** native folder picker; import-only (source vault is not written).
- **TXT / Markdown files:** native file picker; content becomes an editable note.
- **PDF:** Selectable-text PDF import copies the source into managed storage and creates editable Markdown. Image-only PDFs return unsupported_without_ocr. PDF export writes a readable artifact; OCR remains deferred.

## Known deferred items

- **fsnotify incremental reconciliation:** Managed Markdown trees are watched after workspace activation with a periodic fallback scan.
- **Worker pool (`runtime.NumCPU()`):** Import loops are sequential. A worker pool is deferred; current vault sizes don't justify the complexity.
- **OCR:** Image-only PDF extraction is deferred; those files will report an actionable unsupported result.

## Security (baseline)

- SQLite DB lives in user-scoped app data (not world-readable casual note folders).
- Logs must not contain note bodies, secrets, or PII.
- Markdown is sanitized before render; path traversal and symlink escape are rejected.
- Do not run Logbook elevated; do not disable the WebView2 sandbox.

## License / contribution

See project specs and phase agent files before implementing features outside the active phase.
