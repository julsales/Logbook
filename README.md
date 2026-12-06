# Logbook

Your paperlike study log. Import notes, keep them editable as Markdown, and turn them into local-first study loops.

Logbook is a desktop app built with **Wails v2**, a **Go** backend, **React/TypeScript** frontend, and **SQLite** for app-managed state. Note bodies remain Markdown files; SQLite stores indexes, tags, imports, flashcards, review history, AI caches, retrieval data, and settings.

## What lives in each repository

Logbook is split across two repositories in the Logbook-Team organization ([ADR 0026](docs/decisions/0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md)).

| | **Logbook** (this repository) | **[Logbook-ML](https://github.com/Logbook-Team/Logbook-ML)** |
| --- | --- | --- |
| What it is | The app and everything the app runs | The training of the two downloadable models |
| Language | Go and TypeScript | Python |
| Holds | The desktop app. The ML features inside it: model download, classifier inference (`internal/ml/validity`), ENEM study, Socratic mode and the ML screens (`frontend/src/ml/`). The app's own question generator (`internal/ml/derived`). `cmd/logbook-ml`, the offline commands that need the app's code (`classify-features`, `enem-model-pack`, `rag-eval`, `bench`). | Data and labeling, with the labeling app. Batch generation of the training dataset, which is the source of the question prompts. The commands that only read result files: scoring the RAG answer sheets and the demo plan B pack. Training of the ENEM classifier and the Socratic model. The evaluation of the models themselves. MLflow and the Model Registry. The dashboard. The Airflow DAGs and the inference API the course requires. Notebooks and the course report. Docker Compose. |
| Never holds | Training code, training data, MLflow, Python ML dependencies | Code from Logbook: it does not import or depend on it |

Rule of thumb: if the code runs inside the app, or needs the app's code to run, it belongs in Logbook. If it trains a model, measures a model on its own, or only reads result files, it belongs in Logbook-ML.

The two repositories meet in files, not in code. Logbook-ML trains the classifier and exports it (`validity-model.json`). Logbook packs it with the ENEM questions (`enem-model-pack`), the model is published on Hugging Face, and the app downloads it. The commands in `cmd/logbook-ml` write their results to the `data/` folder of Logbook-ML. [`docs/ml.md`](./docs/ml.md) has a table of examples, the release flow and where each evaluation lives.

## Current capabilities

The original phase plan has been completed far enough that the repository now documents the product by capability instead of by implementation phase.

- Local workspaces with Markdown note CRUD, tags, reconciliation, and recovery.
- Notebooks: each folder of the workspace's Markdown folder is a notebook, its subfolders are sections, with colours, favourites and a Today screen.
- Obsidian/Markdown, TXT, and selectable-text PDF import; a folder becomes notebooks.
- TXT, PDF, Anki TSV compatibility, and real `.apkg` export.
- Editable flashcards, FSRS review scheduling, history, and quizzes.
- Local Ollama model management with hardware-aware model recommendations.
- Note summaries and note-scoped AI study actions.
- Note-specific Ask / Explain / Socratic chat.
- Cross-note RAG chat with citations and supplemental knowledge-base documents.
- Two optional downloadable predictive models (ML track): the ENEM model, which brings ENEM-derived quizzes and flashcards, and the Socratic model, which Socratic mode uses when installed (without it, the mode uses the selected chat model with the Socratic instruction).
- Linux AppImage and Windows NSIS packaging, plus version-tagged GitHub Releases.

## Where to find the rules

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
npm run format:check   # Prettier; `npm run format` rewrites
npm run test:responsive   # layout in a real browser; see below
```

`test:responsive` renders every screen with the Go bindings stubbed, at 800, 1024, 1280 and 1440px wide in both themes, and fails on sideways scroll or a control that is cut off or missing. It needs a Chromium already on the machine (the one Playwright manages, the system Chrome, or the binary named by `LOGBOOK_CHROMIUM`) and never downloads one. `RESPONSIVE_ONLY=<pattern>` runs only the matching screens. The screens live in `frontend/responsive/screens.mjs`: add a new screen there.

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

- **Obsidian / Markdown folders:** native folder picker; import-only, source vault is never written. The folder is copied into new notebooks (one per subfolder, or one for the whole folder) and never merged into an existing one.
- **TXT / Markdown files:** native file picker; imported content becomes an editable note.
- **PDF:** selectable-text PDFs can become editable Markdown or supplemental AI source documents depending on the flow. Image-only PDFs remain unsupported without OCR.

## Local AI memory tips

Chat sends a context window sized for your model and GPU (Settings, Context size; Auto by default). If you run Ollama yourself and want larger windows on a small GPU, start it with `OLLAMA_FLASH_ATTENTION=1` and `OLLAMA_KV_CACHE_TYPE=q8_0`: the KV cache then takes about half the memory with very small precision loss (see the [Ollama FAQ](https://docs.ollama.com/faq)). `ollama ps` shows the context and whether the model runs on the GPU.

## Security baseline

- App-managed SQLite data lives in user-scoped application storage with restrictive permissions.
- Logs must not contain note bodies, prompts, model responses, secrets, or PII.
- Markdown and imported content are treated as untrusted input and sanitized before rendering.
- Filesystem operations reject path traversal and symlink escapes.
- Managed Ollama is loopback-only.
- Do not run Logbook elevated or disable the WebView2 sandbox.

## Documentation

Start at [`docs/README.md`](./docs/README.md) when you need contributor or repository documentation. Do not add new standalone plans or duplicate architecture docs; update the canonical document for the relevant domain instead.
