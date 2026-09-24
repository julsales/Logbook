# Logbook — Phase 1 Agent

## Mission

Build the Windows-first local note foundation: Wails v2 + Go + React/TypeScript + Tailwind, SQLite, local imports, editor, tags, export, and future-ready review schema.

## Stack

- Desktop: Wails v2; Go backend; React/TypeScript frontend.
- UI: Tailwind, react-window, paperlike design from `specs/DESIGN.md`.
- DB: SQLite via go-sqlite3, WAL mode, `PRAGMA cache_size=10000`.
- Imports: Obsidian vault via fsnotify read-only import; TXT/Markdown via native file picker.
- API docs: Swaggo (`swag` + `http-swagger`) for backend contract inspection when local API surfaces are exposed.
- Dev/test infra: Docker / Docker Compose for reproducible dev, CI parity, integration tests, and packaging checks; do not require Docker for normal desktop use.
- Logging: log/slog + lumberjack rotation + Wails logger adapter.

## Scope

Implement:

- Wails app scaffold and Windows launch path.
- Workspace create/open.
- SQLite schema, migrations, indexes, app settings.
- Create generic review tables (`review_items`, `review_logs`) now so future flashcard and note scheduling can reuse one backend without schema churn.
- Manual note creation/edit/delete — core note CRUD in the app.
- Obsidian Markdown import — import-only, never write back; selected via native folder picker, not typed paths.
- PDF import — selected via native file picker, parsed via pdfcpu, copied into managed storage, and converted to editable Markdown with source metadata.
- TXT import — selected via native file picker, then normalized into editable note content; do not require typed paths.
- Virtualized note list, note editor, manual tags.
- Markdown/TXT/JSON/Anki/PDF export.
- All notes remain Markdown and hand-editable after import/export.
- If supplemental KB storage exists later, it lives in Settings and is not part of the core note list.
- Slides export is out of Phase 1; keep the data model export-friendly for later.
- Import/export progress via async Wails events.

Do not implement: Ollama, model downloads, AI summaries, flashcards, user-facing FSRS behavior, quiz/review history, Notion, BYOK, licensing/payments, OCR, cloud TTS, bidirectional sync, or macOS packaging. Linux AppImage packaging lives in `build/linux/` and `scripts/`; keep it WebKit2GTK 4.1 and KDE-portal-friendly.

## Architecture Rules

- Sync Wails bindings only for operations under 50ms.
- Imports, exports, file scans, migrations, and parsing run async and stream progress through Wails events.
- Worker pool capped at `runtime.NumCPU()`.
- fsnotify is incremental: reindex only changed files.
- SQLite writes use transactions; long imports batch writes.
- SQLite is app-managed internal state in user-scoped app data; never design core flows around direct user editing of `.db` files.
- Normal imports must open native file/folder pickers; do not ask the user to manually type source paths for standard workflows.
- Implement SQLite/Markdown reconciliation: detect external Markdown changes, refresh derived metadata/indexes, invalidate caches, mark missing files as recoverable, and never silently delete study state.
- React lists use virtualization; async UI uses skeleton/loading states.

## Coding Practices

- Write idiomatic Go: simple, readable, explicit, and easy to scan.
- Avoid clever abstractions, hidden magic, and over-engineered inheritance/framework patterns.
- No god/master classes, giant services, or catch-all managers; split code by responsibility.
- Keep clean boundaries between React UI, Wails bindings, Go use-case services, persistence repositories, external adapters, and domain logic.
- Prefer small functions, plain structs, explicit errors, table-driven tests, and package-level cohesion.
- Do not bury business rules in UI components, SQL migrations, global state, event handlers, or generated code.

## Maintainability

- Keep code easy to change after the phase is complete; do not take shortcuts that make later phases harder.
- Keep files and packages focused by responsibility; split mixed UI, persistence, domain, and IO code before it grows.
- Preserve clean dependency direction: UI -> Wails bindings -> use-case services -> repositories/adapters -> domain primitives. Do not skip layers for convenience.
- Add or update tests for every non-trivial rule, edge case, migration, and failure path touched in this phase.
- Keep names honest and specific; rename vague helpers/managers instead of adding comments to explain bad names.
- Remove dead code, stale TODOs, duplicated helpers, and temporary scaffolding before marking the phase done.
- Update relevant specs, migrations, fixtures, generated bindings/docs, and developer notes in the same change as implementation changes.

## Security

- SQLite DB, WAL, and SHM live in user-scoped app data and must not be world-readable. Keep them away from casual note folders to reduce accidental tampering.
- All SQL uses parameterized statements. Never concatenate user input into SQL.
- Canonicalize paths; reject `..`, symlink escape, and writes outside chosen destinations.
- Markdown/TXT imports are untrusted; sanitize before render; reject `<script>`, `javascript:` URIs, executable content.
- Obsidian vault is read-only/import-only in Phase 1.
- Exports write only to user-chosen directories.
- Logs never include note body content, file contents, API keys, tokens, or PII.
- No `exec.Command` for user-controlled input; prefer Go-native libraries.
- Do not disable WebView2 sandbox; never run Logbook elevated/admin.

## TDD

Strict RED-GREEN-REFACTOR is mandatory:

1. Write one failing test for the behavior.
2. Run it and verify it fails for the expected reason.
3. Implement the smallest passing code.
4. Run the focused test and verify it passes.
5. Refactor only while tests stay green.
6. Run the phase validation suite before marking done.

No production code without a failing test first. If code was written first, delete it and restart with TDD.

Required tests:

- Migration: blank DB creates schema and indexes, including future-ready review tables.
- Workspace: create/open persists metadata.
- Obsidian import: reads Markdown without writing to source vault.
- Reconciliation: external Markdown edits refresh SQLite metadata/indexes and invalidate stale caches without losing study state.
- Missing files: note is marked `needs_relink` / `missing` with recovery options instead of silent deletion.
- Sanitization: strips scripts and unsafe URIs before render.
- Path validation: rejects traversal and symlink escape.
- Export: writes only to selected destination.
- Logging: excludes note bodies, file contents, secrets, PII.
- UI: virtualized note list, editor loading state, import progress state.

## Validation

Run:

```bash
go test ./...
npm run typecheck
npm run test
```

Manual smoke:

1. Launch app.
2. Create workspace.
3. Import small Obsidian folder; confirm source unchanged.
4. Edit a note and add a tag.
5. Export Markdown.
6. Restart and confirm data persists.
7. Inspect logs for no note content/secrets.

## Forbidden

- No raw HTML in Obsidian specs or UI content; use Markdown, Tailwind, and sanitized Markdown rendering.
- No duplicated design tokens in agent files; use `specs/DESIGN.md` as the source of truth.
- No emojis in UI text unless explicitly semantic.
- No blocking the UI; use async Wails events for long work.
- No implementation outside Phase 1 scope unless the user explicitly changes scope.

## Done When

- App launches on Windows.
- Workspace, imports, editor, tags, export, migrations, and logging work.
- Tests and smoke pass with no new warnings.
