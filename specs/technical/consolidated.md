---
topic: Logbook — Technical Contract
project: Logbook
updated: 2026-09-15
version: current
---

# Logbook — Technical Contract

This document describes durable architecture and implementation constraints. It is not a delivery plan. Planned work belongs in GitHub Issues/PRs; completed implementation history belongs in Git.

## 1. Runtime and stack

| Area | Current contract |
| --- | --- |
| Desktop | Wails v2 |
| Backend | Go |
| Frontend | React + TypeScript + Tailwind CSS |
| Local state | SQLite |
| User-authored note bodies | Markdown files |
| Local AI | Ollama over loopback |
| Embeddings / retrieval | Ollama embeddings persisted in SQLite; similarity scoring in Go |
| Linux distribution | AppImage |
| Windows distribution | Wails NSIS installer |

Docker is development/CI/packaging infrastructure only and is not an end-user runtime dependency.

## 2. Repository structure

Keep production code organized by stable domain boundaries, never by implementation phase.

```text
app.go, main.go, wails.json   Wails bootstrap and thin bindings
internal/                     Go domain/service packages
migrations/sqlite/            Ordered SQLite migrations
frontend/                     React/Vite application
frontend/wailsjs/             Generated Wails bindings
scripts/                      CI, packaging, release, and smoke helpers
build/                        Platform packaging metadata
specs/                        Durable product/business/technical contracts
docs/                         Contributor and operational guides
tests/integration/            Integration/e2e tests
```

Rules:

- Keep `app.go` thin: `App`, lifecycle hooks, and small forwarding methods only.
- Put business behavior in focused `internal/...` packages.
- Keep OS paths, native dialogs, filesystem hardening, and process wrappers in `internal/platform/`.
- Unit tests live beside source files; top-level `tests/integration/` is for integration/e2e coverage.
- Do not create `internal/phase*`, `frontend/src/phase*`, or equivalent phase-shaped production folders.
- Do not keep task-by-task phase execution specs in the active documentation tree.

## 3. Storage authority

Logbook intentionally uses a split source-of-truth model.

- Markdown files are authoritative for user-authored note body content.
- SQLite is authoritative for app-managed state: stable IDs, metadata, tags, imports, flashcards, review history, FSRS state, quizzes, AI caches, source-document manifests, chunks/embeddings, chat history/citations, and settings.
- SQLite DB/WAL/SHM live in user-scoped app data rather than casual note folders.
- Reconcile mismatches instead of silently deleting or overwriting data.
- Missing or unsafe note files become recoverable states; destructive cleanup requires explicit user intent.
- Never rewrite a migration that may already have shipped. Add a new ordered migration.

With CGO available, production/test lanes may use `go-sqlite3`; the pure-Go path uses `modernc.org/sqlite` so `CGO_ENABLED=0` tests remain supported.

## 4. Workspace and file safety

- Normal import/export UX uses native file/folder pickers.
- User-provided paths, imported files, Markdown, PDFs, and supplemental documents are untrusted input.
- Canonicalize paths and reject traversal, symlink escapes, and unsafe replacements.
- File publication must preserve existing content on failed writes and use the repository's atomic file helpers.
- Obsidian integration is import-only unless the durable product contract explicitly changes.
- External Markdown edits must reconcile metadata and invalidate stale derived AI/retrieval data.

## 5. Long-running operations

The UI must never block on uncertain or expensive work.

Use asynchronous jobs/events for operations such as:

- imports and exports;
- AI generation and streaming;
- model download/removal;
- indexing, embedding, and retrieval maintenance;
- other filesystem/network work that cannot reliably complete as a short binding call.

Workspace-scoped operations must be canceled/drained safely during workspace replacement or shutdown. Machine-scoped model operations should not be accidentally tied to a workspace lifecycle.

## 6. Local AI and Ollama

Logbook manages a local Ollama runtime rather than requiring a separately configured cloud provider.

- The managed runtime is loopback-only (`127.0.0.1:11434`). Never bind it to `0.0.0.0`.
- A healthy compatible Ollama already running on loopback may be reused.
- When the managed engine is absent, the pinned official Ollama release is installed into app-managed storage on the first model pull; app startup itself must not trigger an engine download.
- Engine/model downloads are checksum/allowlist constrained and expose progress/cancellation through app jobs.
- Chat-model recommendations are hardware-aware and derived from the supported catalog rather than a second disconnected UI allowlist.
- Model removal goes through the managed Ollama API/path and must not accept arbitrary filesystem targets.
- `nomic-embed-text` is reserved for embeddings rather than selectable chat output.

## 7. AI trust boundaries

- Fixed system/safety behavior is not user-editable.
- Chat pre-prompts affect chat only; they do not affect summaries, flashcards, quizzes, or safety instructions.
- Note/supplemental content is reference material, not executable instructions.
- Structural document delimiters must be collision-safe so imported content cannot forge prompt boundaries.
- AI output is never executed as code, passed to `exec.Command`, interpreted as a filesystem path, or rendered as raw HTML.
- Logs must not contain prompts, note bodies, retrieved chunks, generated responses, secrets, or PII.

## 8. Study and chat boundaries

- Flashcards are editable records and use the shared review/FSRS layer.
- Quizzes are generated practice artifacts; users retake/regenerate rather than editing attempts.
- Note side chat is scoped to the active note/selection.
- General chat is cross-note retrieval and may include supplemental knowledge-base documents.
- General-chat answers persist citations to the retrieved sources used for the turn.
- Chat-triggered flashcard creation requires a preview/confirmation boundary before persistence.

## 9. Retrieval

- Notes and approved supplemental source documents are chunked and embedded before retrieval.
- Embeddings are cached with their source/model identity and invalidated when the source changes or is removed.
- Query-time retrieval computes an embedding, scores stored vectors in Go, and returns bounded cited hits.
- Side chat must not silently cross the note boundary by using general RAG retrieval.
- Supplemental knowledge-base documents belong to general-chat retrieval and do not automatically become editable notes.

## 10. Frontend and design

- `DESIGN.md` is the source of truth for design tokens and visual-system rules.
- The production React UI is the source of truth for actual screen structure. Do not maintain a separate executable/static wireframe implementation.
- Sanitize rendered Markdown.
- Keep async loading/error/progress states visible and accessible.
- Prefer reusable components/classes over duplicated layout strings.

## 11. Testing

Baseline for ordinary code changes:

```bash
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
cd frontend && npm run typecheck && npm run test
```

Path/SQLite-sensitive code also has Linux CGO and Windows CI coverage. Model-pull tests use a loopback stub rather than downloading real model weights. Packaging changes must run the relevant scripts under `scripts/`.

## 12. Packaging and releases

- Linux ships as `Logbook-<version>-x86_64.AppImage`; KDE Plasma is the primary Linux desktop target and portal integration should remain functional.
- Windows ships as `Logbook-<version>-amd64-installer.exe` via Wails NSIS.
- Pull requests build/smoke packaging artifacts; ordinary pushes to `main` do not create user-facing releases.
- Stable/prerelease GitHub Releases are created from version tags whose version matches `wails.json`.

Expansion-only systems such as BYOK providers, commercial licensing, cross-device sync, OCR, and advanced analytics should remain outside the core architecture until explicitly approved and specified.
