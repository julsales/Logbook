# Logbook

Your paperlike study log. Import notes, keep them editable as Markdown, and turn them into local-first study loops.

Logbook is a desktop app built with **Wails v2**, a **Go** backend, **React/TypeScript** frontend, and **SQLite** for app-managed state. Note bodies remain Markdown files; SQLite stores indexes, tags, imports, flashcards, review history, AI caches, retrieval data, and settings.

## Current capabilities

The original phase plan has been completed far enough that the repository now documents the product by capability instead of by implementation phase.

- Local workspaces with Markdown note CRUD, tags, reconciliation, and recovery.
- Obsidian/Markdown, TXT, and selectable-text PDF import.
- TXT, PDF, Anki TSV compatibility, and real `.apkg` export.
- Editable flashcards, FSRS review scheduling, history, and quizzes.
- Local Ollama model management with hardware-aware model recommendations.
- Note summaries and note-scoped AI study actions.
- Note-specific Ask / Explain / Socratic chat.
- Cross-note RAG chat with citations and supplemental knowledge-base documents.
- Two optional downloadable predictive models (ML track): the ENEM model, which brings ENEM-derived quizzes and flashcards, and the Socratic model, which Socratic mode uses when installed (without it, the mode uses the selected chat model with the Socratic instruction).
- Linux AppImage and Windows NSIS packaging, plus version-tagged GitHub Releases.

## ML track

Model training lives in a separate repository, [Logbook-Team/Logbook-ML](https://github.com/Logbook-Team/Logbook-ML): data, Python training, MLflow, the ML dashboard and the evaluation of the models themselves. This repository runs the trained models: the classifier inference in Go (`internal/ml/validity`), the model downloads, Socratic mode, the ML screens, and the offline command line `cmd/logbook-ml` that needs the app's code (for example `enem-model-pack`, `classify-features`, `rag-eval`). [`docs/ml.md`](./docs/ml.md) has a table of what goes where, how a trained model reaches the app, and where each evaluation lives.

Repository rules: [`AGENTS.md`](./AGENTS.md). Documentation map: [`docs/README.md`](./docs/README.md). Durable product and architecture specs live under [`specs/`](./specs/). Design tokens: [`DESIGN.md`](./DESIGN.md).

## Prerequisites

- Go 1.26 (see `go.mod`)
- Node.js 20+
- Windows: WebView2 runtime (normally present on current Windows installations)

With CGO available, Logbook uses `go-sqlite3`; with `CGO_ENABLED=0`, it uses the pure-Go `modernc.org/sqlite` fallback.

## Setup and run

```bash
# Linux
./install.sh
```

```powershell
# Windows
.\install.ps1
```

Both scripts are idempotent. Pass `--no-run` / `-NoRun` to build without launching, and `--clean` / `-Clean` to remove build artifacts first.

## Develop

```bash
cd frontend && npm ci && cd ..
go tool wails dev -nosyncgomod
```

On Ubuntu 24.04 / WebKit2GTK 4.1 environments, use:

```bash
go tool wails dev -nosyncgomod -tags webkit2_41
```

For frontend-only iteration:

```bash
cd frontend
npm run dev
```

## Test

```bash
# Go
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...

# Frontend
cd frontend
npm run typecheck
npm run test
```

Additional checks used by CI and packaging work:

```bash
scripts/check-linux-packaging-sources.sh
scripts/check-windows-packaging-sources.sh
tests/ci/test-model-pull.sh
```

`tests/ci/test-model-pull.sh` uses a loopback Ollama stub; it does not download real model weights.

CI includes Linux pure-Go tests, Linux CGO/path/SQLite coverage, Windows path/SQLite coverage, AppImage packaging smoke tests, and Windows NSIS smoke tests.

## Build

```bash
# Linux / WebKit2GTK 4.1
go tool wails build -skipbindings -nosyncgomod -tags webkit2_41

# Windows
go tool wails build -skipbindings -nosyncgomod
```

Artifacts are written under `build/bin/`.

### Linux AppImage

The Linux release artifact is `Logbook-x86_64.AppImage`.

```bash
scripts/package-linux-appimage.sh
scripts/smoke-linux-appimage.sh
```

The AppImage is built against an Ubuntu 22.04-era glibc baseline and smoke-tested across current Ubuntu, Debian, Fedora, Arch, openSUSE Tumbleweed, and KDE-oriented environments. KDE Plasma is the primary Linux desktop target; file dialogs use desktop portals where available.

Docker is available for packaging reproducibility, not as an end-user runtime dependency:

```bash
docker build -f build/linux/Dockerfile.appimage -t logbook-appimage .
docker run --rm -e APPIMAGE_EXTRACT_AND_RUN=1 -v "$PWD/build/bin:/src/build/bin" logbook-appimage
```

### Windows NSIS

```bash
go tool wails build -skipbindings -nosyncgomod -nsis
scripts/smoke-windows-exe.sh
```

Wails produces `logbook.exe` and `logbook-amd64-installer.exe`. The installer bootstraps WebView2 when needed.

### Stable releases

Stable downloadable builds come from GitHub Releases, not CI artifacts. A release tag must match `info.productVersion` in `wails.json`.

```bash
# after bumping info.productVersion and committing it
git tag v0.1.0
git push origin v0.1.0
```

The release workflow publishes versioned Linux AppImage and Windows NSIS artifacts with SHA-256 checksums. Tags with a suffix such as `v0.1.0-rc.1` are prereleases.

## Wails bindings

After changing exported methods on `App`, regenerate frontend bindings:

```bash
go tool wails generate module
```

The Wails CLI version is pinned in `go.mod`; using `go tool wails` avoids
depending on a globally installed version. Binding generation updates
`frontend/wailsjs/` so TypeScript stays aligned with the backend API.
Regular builds skip that generation and Go module syncing so they do not
leave generated bindings or `go.mod` modified in the working tree.

## Repository layout

```text
app.go, main.go, wails.json   Wails entry and thin bindings
app_ml.go                     Wails methods and wiring of the ML-track features
internal/                     Focused Go domain/service packages
internal/ml/                  ML-track packages: model download, inference, ENEM study, evaluation
migrations/sqlite/            Ordered SQLite migrations
frontend/                     React + Vite frontend (tests in frontend/src/tests/; ML screens in frontend/src/ml/)
specs/                        Durable product/business/technical contracts
docs/                         Contributor and operational documentation
tests/ci/                     CI test scripts (model pull, artifact cleanup)
tests/docs/                   Documentation/spec consistency checks
tests/integration/            Integration/e2e coverage
cmd/logbook-ml/               Offline ML commands that need the app's code (training is in Logbook-ML)
scripts/                      CI, packaging, release, and smoke helpers
```

`PLAN.md` and the old standalone wireframe implementation are intentionally not part of the active documentation tree, and the phase-by-phase agent execution specs are kept only as history in `specs/history/`. Their history remains available through Git.

## Import behavior

- **Obsidian / Markdown folders:** native folder picker; import-only, source vault is never written.
- **TXT / Markdown files:** native file picker; imported content becomes an editable note.
- **PDF:** selectable-text PDFs can become editable Markdown or supplemental AI source documents depending on the flow. Image-only PDFs remain unsupported without OCR.

## Security baseline

- App-managed SQLite data lives in user-scoped application storage with restrictive permissions.
- Logs must not contain note bodies, prompts, model responses, secrets, or PII.
- Markdown and imported content are treated as untrusted input and sanitized before rendering.
- Filesystem operations reject path traversal and symlink escapes.
- Managed Ollama is loopback-only.
- Do not run Logbook elevated or disable the WebView2 sandbox.

## Documentation

Start at [`docs/README.md`](./docs/README.md) when you need contributor or repository documentation. Do not add new standalone plans or duplicate architecture docs; update the canonical document for the relevant domain instead.
