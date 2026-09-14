---
topic: Logbook — Technical Specifications
project: Logbook
created: 2026-06-10
updated: 2026-09-14
version: v0.2 — MVP
---

# Logbook — Technical Specifications

> **Your paperlike study log** — import notes from Obsidian, TXT, and PDFs first. Local AI turns them into flashcards and summaries. Everything stays on your machine.

> Expansion-only systems live in [[Projects/Logbook/specs/technical/expansion-appendix|Technical Expansion Appendix]].

---

## 1. Technical Stack

| Layer               | Technology                                                     | Rationale                                                                                                                                                                                           |
| ------------------- | -------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Desktop framework   | **Wails v2**                                                   | Go backend + React/TypeScript frontend. Windows native binary; Linux ships as `Logbook-x86_64.AppImage` (WebKit2GTK 4.1, KDE Plasma as the primary desktop)                                                                                                                            |
| Backend / logic     | **Go**                                                         | File sync, Ollama calls, PDF/Markdown parsing, CAG/RAG pipeline                                                                                                                                     |
| Frontend / UI       | **React + TypeScript + Tailwind CSS**                          | Paperlike design — warm cream backgrounds, soft shadows, serif typography (IBM Plex Serif + JetBrains Mono), subtle paper textures, card-based layouts mimicking index cards                        |
| Local database      | **SQLite** (go-sqlite3)                                        | Metadata, chunk cache, vector store references, flashcard history, generic review-item scheduling state, supplemental knowledge base manifest, prompt scoping settings                                                                    |
| Vectorization / RAG | **Ollama** (nomic-embed-text) + **sqlite-vec**                 | Local embeddings + similarity search. Model auto-downloaded on first launch                                                                                                                         |
| LLM/RAG framework   | **Go-first custom pipeline** with optional lightweight helpers | Avoid reinventing provider, embedding, retriever, and chain abstractions where they save time, but keep Logbook-specific CAG/RAG routing, storage schema, and security rules in first-party Go code |
| Local AI            | **Ollama** (embedded — shipped with Logbook)                   | Ollama binary bundled in installer. Spawned as child process. Hardware probe (OS RAM + NVIDIA VRAM) filters the official Ollama catalog by estimated load and prefers tool-calling models. Models downloaded automatically — zero user friction |
| Prompt scoping      | **Chat-only pre-prompts** + fixed system prompts               | Chat pre-prompts affect side/general chat only. Summaries, flashcards, and quizzes use fixed internal prompts that ignore chat pre-prompts                                                          |
| Chat modes          | **Ask / Explain / Socratic**                                   | Both note-specific side chat and general RAG chat support mode switching without changing storage, retrieval boundaries, or fixed study-generation prompts                                           |
| Knowledge base      | **Supplemental KB** (Markdown/TXT/PDF) + vault index           | Settings-managed reference corpus for general chat RAG; separate from core notes and separate from study-artifact generation                                                                        |
| PDF parsing         | **pdfcpu** (Go)                                                | Text extraction, metadata, and images. Consider Docling only if parsing quality becomes a blocking issue for complex PDFs                                                                           |
| API docs            | **Swaggo** (`swag` + `http-swagger`)                           | Generate OpenAPI/Swagger docs from Go annotations for local API inspection, backend contract clarity, and future integration/testing support                                                     |
| Dev/test infra      | **Docker / Docker Compose**                                     | Reproducible development, CI parity, integration tests, packaging checks, and optional local service mocks. Not required for end-user desktop runtime                                           |
| External sync       | **Obsidian vault** (filesystem watch)                           | Import-first local source for the current roadmap                                                                                                   |

---

## 1.0 Repository Structure Conventions

Logbook should follow normal **Go app + Wails app** conventions rather than phase-shaped code folders.

### 1.0.1 Repository Shape

```text
logbook/
├─ main.go
├─ app.go
├─ go.mod
├─ go.sum
├─ wails.json
├─ README.md
├─ AGENTS.md
├─ .gitignore
│
├─ internal/
│  ├─ app/             ← app lifecycle, logger factory, Wails↔️slog adapter
│  ├─ config/          ← user settings, app config persistence
│  ├─ database/        ← SQLite connection, migrations runner, query helpers
│  ├─ workspace/       ← workspace CRUD, metadata, directory management
│  ├─ notes/           ← note CRUD, tags, Markdown read/write
│  ├─ ingest/          ← Obsidian/TXT/PDF import pipelines
│  ├─ ai/              ← Ollama lifecycle, LLM client, prompt templates
│  ├─ flashcards/      ← flashcard CRUD, generation from notes
│  ├─ review/          ← generic FSRS engine, review_items/review_logs
│  ├─ quizzes/         ← quiz generation, attempt tracking
│  ├─ rag/             ← vector embeddings, chunk retrieval, semantic search
│  ├─ search/          ← SQLite FTS text search, title/tag filtering
│  ├─ export/          ← Markdown/TXT/JSON/Anki/PDF export
│  └─ platform/        ← OS-specific: file paths, native dialogs, process mgmt
│
├─ frontend/
│  ├─ src/
│  ├─ public/
│  ├─ package.json
│  ├─ vite.config.ts
│  └─ wailsjs/
│
├─ migrations/
│  └─ sqlite/
│
├─ assets/
├─ build/
│  └─ linux/           ← AppImage desktop, AppStream, AppRun hooks
├─ scripts/            ← AppImage package/smoke/distro checks
├─ Dockerfile.appimage ← Ubuntu 22.04 packaging image (not an end-user runtime)
├─ docs/
├─ specs/
└─ tests/
   └─ integration/    ← integration & e2e tests only; unit tests live beside source (*_test.go)
```

### 1.0.2 Wails / Go Conventions

- Keep `main.go`, `app.go`, `go.mod`, `go.sum`, and `wails.json` at repo root. This matches normal Wails expectations and makes bootstrap files easy to find.
- `app.go` should stay thin: Wails bindings and lifecycle entrypoints only. Push real business logic into `internal/...` packages.
- `app.go` contains only the `App` struct, Wails lifecycle hooks (`startup`,
  `shutdown`), and thin one-line method forwarding to `internal/` services.
- `internal/app/` contains app-level infrastructure that `app.go` delegates to:
  logger factory, Wails↔️slog adapter, and any cross-cutting app lifecycle logic.
- Do not add feature-specific binding files (e.g. `workspace_bindings.go`,
  `picker_bindings.go`) at root. Feature methods on `App` go in `app.go`
  as thin forwarding calls. Business logic lives in `internal/` packages.
- Prefer `internal/` over `pkg/` for app-private code. Logbook is an application, not a reusable public Go library.
- Do not introduce `cmd/` unless Logbook later gains separate binaries such as migration tools or a standalone CLI.
- Keep generated Wails frontend bindings inside `frontend/wailsjs/`; do not mix generated code into handwritten frontend helpers.
- Keep handwritten backend code, generated Wails bindings, generated Swagger artifacts, migrations, and build assets clearly separated.

### 1.0.3 Package Naming Rules

- Use short domain package names: `workspace`, `notes`, `ingest`, `database`, `ai`, `rag`, `export`, `platform`.
- Avoid vague or layered bucket names such as `backend_workspace`, `backend`, `services`, `helpers`, or `utils` unless a package truly represents that concept.
- Prefer package names that match business or technical boundaries rather than implementation phases.

### 1.0.4 Phase Structure Rule

- Build phases belong in `specs/`, not in the production code layout.
- Do **not** create folders like `internal/phase1`, `internal/phase2`, or `frontend/src/phase3`.
- Phase planning and agent execution files may stay under `specs/agents/phase-*/AGENTS.md`, but implementation code should land in stable domain folders.
- If phase navigation becomes visually noisy, flatten supporting overview docs (for example, phase summaries or maps) before flattening production package boundaries.

### 1.0.5 Immediate Cleanup Guidance

- Rename `backend_workspace/` to `internal/workspace/`.
- Keep root Wails files where they are; do not move bootstrap files into deep internal folders.
- Grow new backend capabilities by adding focused packages under `internal/` instead of adding more root-level Go files.

### 1.0.6 Linux AppImage

- The Linux deliverable is `Logbook-x86_64.AppImage`, produced by `scripts/package-linux-appimage.sh` from `build/linux/` metadata and the Wails binary (`-tags webkit2_41`).
- Package on Ubuntu 22.04 so the ELF's glibc ceiling stays at 2.35. That image is the one that should run on Ubuntu 22.04/24.04, Debian 12+, Fedora, Arch, openSUSE Tumbleweed, Kubuntu, and KDE neon.
- KDE Plasma is the primary desktop: `StartupWMClass=logbook`, `GTK_USE_PORTAL=1` (xdg-desktop-portal-kde), and no forced `GDK_BACKEND=x11`. NVIDIA hosts also set `WEBKIT_DISABLE_DMABUF_RENDERER=1` to avoid WebKitGTK crashes under Plasma Wayland.
- Bundle WebKit2GTK 4.1 helper processes and set `WEBKIT_EXEC_PATH`. Do not bundle NVIDIA/Mesa driver libraries; the session compositor owns GPU.
- `Dockerfile.appimage` is packaging/CI infrastructure only. Docker is not an end-user runtime.
- CI mirrors the Windows path/SQLite lane with a Linux CGO job. Both lanes run model-pull tests against a 127.0.0.1 Ollama stub (`scripts/test-model-pull.sh`); they do not download real weights.
- Pull requests also build the AppImage and smoke it on Ubuntu 24.04 plus Debian, Fedora, Arch, Tumbleweed, and an Ubuntu image with `xdg-desktop-portal-kde`. Pull requests build the Windows NSIS installer and smoke `logbook.exe` with `LOGBOOK_PACKAGING_SMOKE=1`. Pushes to `main` do not publish installers.
- Stable builds are GitHub Releases created from `vMAJOR.MINOR.PATCH` tags. The tag's version must match `info.productVersion` in `wails.json`. The Release workflow attaches `Logbook-<version>-x86_64.AppImage` and `Logbook-<version>-amd64-installer.exe` plus SHA-256 checksums.

### 1.0.7 Windows NSIS

- The Windows deliverable is the Wails NSIS installer (`logbook-amd64-installer.exe`), produced by `go tool wails build -nsis` from `build/windows/installer/`.
- CI smokes the unpacked `logbook.exe` with `LOGBOOK_PACKAGING_SMOKE=1` so the packaged binary starts without a GUI. The installer is the user-facing artifact.
- Model pull uses the same Go HTTP `/api/pull` path as Linux; the bundled binary name is `ollama.exe` under app-data.

---

## 1.1 AI Backend Architecture — Multi-Backend Abstraction

Logbook ships with **Ollama embedded** — the user never installs a separate AI runtime. The Go backend manages Ollama as a child process, auto-detects hardware, recommends compatible models, and downloads them with a progress UI.

### 1.1.1 Backend Priority

| Priority | Backend | Configuration | Use Case |
|----------|---------|--------------|----------|
| 1 (default) | **Ollama (embedded)** | Bundled binary, spawned by Logbook. Port `11434` on `127.0.0.1`. Models stored in `%APPDATA%/Logbook/models/` | Zero-setup local AI — works offline, no API keys |

Expansion-only backend details such as BYOK live in [[Projects/Logbook/specs/technical/expansion-appendix|Technical Expansion Appendix]].

### 1.1.2 RAG/CAG Implementation Boundary

Use existing Go libraries where they remove generic plumbing:

- Prefer **LangChainGo** for provider adapters, embedding wrappers, retriever interfaces, streaming helpers, and simple chain composition when it stays lightweight.
- Keep first-party Logbook code for: CAG vs RAG routing, SQLite schema, sqlite-vec persistence, note/chunk metadata, source citation policy, security filtering, cache invalidation, and Wails event streaming.
- Do not introduce Python/Node services for the default MVP RAG path. LlamaIndex, ChromaDB, Unstructured, or Docling are optional experiments only if Go-native implementation quality becomes a blocker.
- Do not use Postgres/pgvector for MVP. It adds a server dependency that conflicts with the local desktop distribution model.

### 1.1.3 Embedded Ollama Lifecycle

```
First Launch:
  1. On first model download, fetch the pinned official Ollama release into `%APPDATA%/Logbook/ollama/` (checksum-verified). App startup does not download the engine.
  2. Set OLLAMA_MODELS=%APPDATA%/Logbook/models/ (self-contained)
  3. Spawn: ollama serve (child process, stdout/stderr captured)
  4. Health check: poll GET localhost:11434/api/tags until 200
  5. Run hardware detection (OS RAM + NVIDIA VRAM via nvidia-smi) → memory budget
  6. Recommend models: filter official Ollama catalog by estimated load, sort by tool-calling rank
  7. User confirms → ollama pull <model> (streams progress via Wails events). Catalog rows show on-disk GB and an in-app Remove action.
  8. ollama pull nomic-embed-text (embeddings model, always required)
  9. Models cached permanently — subsequent launches skip download

Subsequent Launches:
  1. Spawn ollama serve if not already running
  2. Health check → models already present → ready
  3. If ollama serve already running (user installed separately): detect and reuse

Shutdown:
  - On app close: request graceful shutdown of ollama child process
    - Windows: use taskkill or cmd.Process.Kill() (no POSIX signals)
    - Unix (if later): SIGTERM → 5s grace → SIGKILL
  - Grace period: 5s context timeout, then forced kill
```

### 1.1.4 Hardware Detection → Model Recommendation

| Component | Tool | What It Detects |
|-----------|------|----------------|
| VRAM | `nvidia-smi` (when NVIDIA drivers are present) | Total VRAM; missing tools mean CPU-only |
| System RAM | OS probe (`/proc/meminfo` on Linux, `hw.memsize` on macOS, `GlobalMemoryStatusEx` on Windows) | Total RAM |
| GPU vendor | NVIDIA via `nvidia-smi`; otherwise CPU fallback | CUDA GPU or CPU-only. AMD/ROCm is expansion, not MVP |

Recommended chat models are **filtered by estimated load, then sorted by tool-calling rank** (Qwen3 first). This is LM Studio-style selection (what fits this machine) without copying LM Studio's HuggingFace/GGUF catalog.

Estimated load: `weightGB * 1.10 + 0.2` (default Ollama tag size + runtime/KV overhead). Budget: VRAM when VRAM >= 1GB, else 50% of RAM for CPU inference. Embeddings are always `nomic-embed-text`. Users may override to any catalog ID via `ValidateModelID`.

Typical recommendations from the current catalog (derived, not a second allowlist):

| Memory | Recommended Chat Model | Embeddings Model |
|--------|------------------------|-----------------|
| 4GB VRAM | `qwen3:4b` | nomic-embed-text |
| 6–8GB VRAM | `qwen3:8b` | nomic-embed-text |
| 12GB VRAM | `qwen3:14b` | nomic-embed-text |
| 24GB VRAM | `qwen3:30b` | nomic-embed-text |
| CPU, 8GB RAM | `qwen3:4b` | nomic-embed-text |
| CPU, 16GB RAM | `qwen3:8b` | nomic-embed-text |

Catalog IDs stay official Ollama library names only. GGUF paths, URLs, and unknown IDs are rejected.

User can override the recommendation from the titlebar and AI-surface chip (`ListChatModelChoices` / `SelectedChatModel` / `SetSelectedChatModel`). `ListChatModelChoices` carries each choice's installed state, catalog summary, and weight, so the chip flags a selection whose weights are missing and its menu groups by hardware fit and shows the same facts as the Settings library; the chip re-reads that state when a pull ends, and Settings follows the chip's change event. Choice is saved as `chat.model` in the existing `settings` table and can change anytime. Empty setting means “use the hardware recommendation.” Settings follows `wireframe/index.html` for page chrome (`ListDownloadableModels` / `StartModelPull` / `CancelModelPull` / `RemoveModel`): section nav plus same-width Active Model, Models, and Chat Pre-Prompt cards. Backend health is one line inside Active Model rather than a card of its own, and a backend that has not been asked to start reads as standby, not as an error. Model rows share one column grid (name plus catalog summary, size, flag, action) and the non-recommended catalog sits behind a filterable fixed-height scroll. `StartModelPull` starts or reuses a loopback Ollama runtime (HTTP `/api/pull` preferred) and returns the Operations job id, so `CancelModelPull(jobID)` stops an in-flight pull and emits `model:pull` with status `canceled`. `RemoveModel` deletes an allowlisted model through loopback `/api/delete`; a model that is already gone is not an error. GGUF paths, URLs, unknown IDs, and `nomic-embed-text` are rejected as chat choices.

> [!warning] Anti-prompt-injection constraint
> Imported documents are untrusted. System prompt and user content must be separated by clear delimiters in every AI call. AI output is never executed as code or passed to `exec.Command`. Only download models from Ollama's official library — no arbitrary GGUF URLs in MVP.

---

## 2. Architecture Diagram

```mermaid
graph TB
    subgraph Frontend["React Frontend — Never Blocks"]
        UI[UI Components<br/>React + Tailwind]
        Store[Client State<br/>React state / context]
        VirtualList[Virtualized List<br/>react-window]
        SideChat[Side Chat UI<br/>CAG: open note only]
        GeneralChat[General Chat UI<br/>RAG over vault index]
    end

    subgraph Backend["Go Backend"]
        Router[Router<br/>Sync calls < 50ms]
        Events[Event Emitter<br/>Async Wails events]
        Pool[Worker Pool<br/>NumCPU goroutines]
        SQLite[(SQLite<br/>WAL mode)]
        LLMClient[LLM Client<br/>Multi-backend abstraction]
        OllamaProc[Ollama Child Process<br/>ollama serve — spawned by Go]
        CAGSvc[CAG Service<br/>single-document context]
        RAGSvc[RAG Service<br/>chunk retrieval + vector search]
    end

    subgraph Storage["Local Storage"]
        Vault[Obsidian Vault<br/>Filesystem]
        PDFs[PDF Directory]
        ModelStore[Model Store<br/>%APPDATA%/Logbook/models/]
        ChunkIndex[Chunk Index<br/>SQLite + sqlite-vec]
    end

    subgraph AI["AI Backends"]
        OllamaAPI[Ollama API<br/>localhost:11434]
    end

    UI -->|Wails bindings async| Router
    UI -->|Wails events stream| Events
    Router --> Pool
    Pool --> SQLite
    Pool --> LLMClient
    Pool --> CAGSvc
    Pool --> RAGSvc
    CAGSvc --> LLMClient
    RAGSvc --> LLMClient
    RAGSvc --> ChunkIndex
    LLMClient -->|primary| OllamaProc
    OllamaProc -->|HTTP| OllamaAPI
    OllamaAPI --> ModelStore
    Pool -->|fsnotify| Vault
    Pool -->|pdfcpu| PDFs
    Events -->|Tokens / Progress / Model DL / Chat stream| UI
    SideChat --> CAGSvc
    GeneralChat --> RAGSvc
    SQLite -->|Embeddings cache| ChunkIndex
```

### 2.1 Frontend ↔ Backend Contract (Critical)

- **Synchronous Go functions** → only operations under 50ms
- **Asynchronous Wails events** → everything long or uncertain (AI, import, sync, embeddings, network)
- Side chat may use CAG directly for the active document; general chat uses RAG over the vault index and is the default cross-note/general-purpose chat surface.
- Chat must support note-scoped and selected-section-scoped commands for flashcard generation and quiz launch without navigating away from the conversation surface.
- Active-recall chat flows such as quiz, Socratic review, self-summary, and explicit mark-reviewed actions may feed a future note-level FSRS system if that expansion is ever added, but passive explanation-only chat must not auto-schedule note reviews.

### 2.1.3 Chat Modes And Command Surface

- **Ask mode:** direct answers grounded in the active note (side chat) or retrieved corpus (general chat).
- **Explain mode:** same grounding, but optimized for clearer teaching-oriented explanation.
- **Socratic mode:** asks one grounded follow-up question at a time, probes misconceptions, and gives a concise rescue explanation when the user is stuck.
- **Study action registry:** chat exposes invokable study actions/skills such as `create_flashcards`, `start_quiz`, `summarize_selection`, and `explain_selection`. These are not chat modes; they are typed actions routed by intent from any mode.
- **Command surface:** chat can trigger downstream study actions — at minimum, flashcard generation and quiz launch from the current note or a selected section.
- **Persistence boundary:** chat-triggered flashcard generation must preview/confirm before saving cards; chat-triggered quiz flows can launch ephemeral generated practice without creating hand-edited note content.

### 2.2 Content Storage Contract

- Source notes are stored as editable Markdown files.
- SQLite is app-managed internal state, not a user-editable document format. Users manage data through Logbook UI, export flows, backup/restore, and portable content files rather than by editing `.db` files directly.
- SQLite DB, WAL, and SHM files live in user-scoped app-data directories, not beside casual note files, to reduce accidental tampering while preserving local ownership.
- Users can create notes manually inside Logbook; those notes use the same Markdown storage as imported notes.
- Imported notes remain hand-editable after import.
- TXT import is normalized into editable Markdown/plain-text note content.
- Import flows must open the native user file/folder explorer (file picker / directory chooser). Do not ask users to type raw filesystem paths for normal imports.
- AI summaries are stored as editable Markdown artifacts.
- AI flashcards are editable records in SQLite and/or Markdown-backed exports.
- Basic export supports Markdown, TXT, JSON, Anki, and PDF.
- TXT export strips Markdown syntax where reasonable while preserving readable note text.
- PDF export is a rendered/sharable view of selected notes or summaries, not the authoritative source format.
- Slides export is a later workflow and can be implemented as a generated deck from selected notes/summaries.
- AI-generated quizzes are generated artifacts; they are not intended to be hand-edited like notes. Re-generate or retake instead.
- Phase 2 FSRS covers flashcards only. Any future note/topic scheduling must reuse the same scheduling backend with generic review items rather than a second disconnected scheduler.
- Any rendered Markdown must still be sanitized before UI display.

> [!warning] Inverting this contract after the frontend is built requires extensive refactoring.



### 2.2.1 SQLite ↔ Markdown Reconciliation

Logbook uses a split source-of-truth model:

- Markdown files are authoritative for user-authored note body content.
- SQLite is authoritative for app-managed state: stable IDs, metadata, tags/indexes, import records, flashcards, review history, FSRS scheduling, AI caches, embeddings/chunks, and settings.

Mismatch handling:

- If a Markdown file changes outside Logbook, detect by modified time and/or content hash, re-read it, update SQLite metadata/search indexes, and invalidate stale AI summaries, chunks, embeddings, and caches.
- If a Markdown file is missing, mark the note as `missing` / `needs_relink` instead of silently deleting SQLite state. Offer locate file, remove from workspace, or restore from backup/export.
- If SQLite metadata differs from Markdown content, prefer Markdown for note body/title-derived content and refresh derived metadata. Do not overwrite the file unless the user explicitly saves from Logbook.
- If SQLite is missing or corrupted, run integrity checks, stop writes on failure, offer restore from backup, and rebuild the note index from Markdown where possible. Warn clearly that app-managed state such as flashcards, review history, FSRS state, settings, and AI caches may require backup restore.
- Preserve study history and review state whenever possible; destructive cleanup requires explicit user confirmation.

---

## 3. Screen Layout — Paperlike

The app preserves 4 fixed regions from the original layout, finished with a paperlike treatment — warm cream background (`#F5F0E8`), soft shadows mimicking paper depth, and slightly rounded card corners:

| Region | Dimensions | Content |
|--------|-----------|---------|
| Titlebar | 44px | Logo, top-level navigation (Notes / Sync), Ollama status |
| Icon sidebar | 56px | Vertical navigation: Notes, Sync, Settings — icon-only, no labels |
| Note list | 260px | Search field, source filters (chips), note cards |
| Main area | flex | Note editor or Sync/Settings screen |
| AI panel | 340px (drawer) | Opens laterally on 'Study with AI' click |

### 3.1 Paperlike Visual Principles

- **Colors:** Warm cream backgrounds (`#F5F0E8` base, `#F0EBE0` surfaces, `#EBE5D8` elevated)
- **Shadows:** Soft, slightly offset (mimicking paper layers, not floating cards)
- **Borders:** Subtle (`#E0D8C8`) — like very faint pencil lines
- **Typography:** IBM Plex Serif for body (warm serif, like a printed page), JetBrains Mono for code
- **Corners:** Slightly rounded (4px) — not sharp like dev tools, not pill-shaped like social apps

---

## 4. Performance Architecture

### 4.1 The 3 Bottlenecks and Solutions

| Bottleneck | Solution |
|-----------|----------|
| AI generation blocking UI | Token-by-token streaming via Wails events. UI never blocks. |
| Large vault import on startup | Incremental background indexing with worker pool. Only changed files are reindexed. |
| Slow semantic search | Pre-computed embeddings saved in SQLite. Search only computes the query embedding. |

### 4.2 Performance Rules — Go Backend

| ID | Rule |
|----|------|
| PA-01 | Goroutine for long ops — handler returns immediately, result via Wails event |
| PA-02 | Worker pool capped at NumCPU() simultaneous goroutines |
| PA-03 | In-memory cache (sync.Map) for recent note metadata |
| PA-04 | Ollama streaming via /api/generate with stream:true, cancelable via context |
| PA-05 | Pre-computed embeddings — recalculated only when content changes |
| PA-06 | fsnotify incremental — only files with changed mtime are reindexed |

> [!warning] fsnotify edge case
> fsnotify has known issues with OneDrive-synced folders and network drives
> on Windows (delayed or missing events). If the user's vault is on a synced
> path, consider a periodic mtime scan as a fallback.
| PA-07 | Ollama lifecycle managed by Go — spawn on launch, health-check before use, graceful shutdown on exit. Model downloads stream via Wails events — never block the UI |

### 4.3 Performance Rules — SQLite

| ID | Rule |
|----|------|
| PA-08 | **PRAGMA journal_mode=WAL** mandatory |
| PA-09 | Indexes on notes.source, notes.tag, notes.updated_at |
| PA-10 | Note chunking at max 500 tokens for embeddings |
| PA-11 | **PRAGMA cache_size=10000** (~40MB in memory) |
| PA-12 | Batch insert in single transaction for vault import |

### 4.4 Performance Rules — React Frontend

| ID | Rule |
|----|------|
| PA-13 | List virtualization (react-window) — renders only ~15 visible items |
| PA-14 | 200ms debounce on search field |
| PA-15 | Skeleton loaders mandatory on every async component |
| PA-16 | Source filters applied client-side over in-memory list |


---

## 4.5 Recommended Delivery Order

1. **Local note foundation first** — app shell, notes, import, export, persistence.
2. **Study loop second** — flashcard CRUD + FSRS review queue + review logs.
3. **Local AI third** — Ollama lifecycle, summaries, AI study actions.
4. **Note-specific chat fourth** — CAG over the open note before multi-note retrieval.
5. **General RAG fifth** — only after chunking, embeddings, and note-scoped chat are stable.
6. **Expansion workflows last** — BYOK, Notion, sync, licensing, analytics, and note-level FSRS.

### 4.5.1 FSRS Placement

- Create the generic `review_items` / `review_logs` schema in the foundation phase to avoid later migrations and duplicated schedulers.
- Keep user-facing FSRS behavior out of the foundation phase. The first real scheduler UX should start in the flashcard study-loop phase.
- Phase 2 uses `item_type = flashcard`. Future note/topic scheduling can reuse the same backend with `item_type = note` or `topic`.

---

## 5. Expansion Appendix

Appendix maintenance rule: whenever a feature is pushed out of the core roadmap, its technical architecture must be moved or mirrored into the expansion appendix in the same spec pass. Whenever an expansion item becomes core, the appendix and main technical spec must both be updated together.

Expansion-only technical systems have been moved out of the core spec into:

- [[Projects/Logbook/specs/technical/expansion-appendix|Technical Expansion Appendix]]

This includes:
- optional BYOK cloud backend details
- cross-device P2P sync
- licensing / activation
- future note-level FSRS scheduling
- other non-core integration/commercial workflows
