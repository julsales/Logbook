# Logbook — Phase 1 Agent

## Mission

Build the Windows-first local note foundation: Wails v2 + Go + React/TypeScript + Tailwind, SQLite, local imports, editor, tags, export, and future-ready review schema.

## Stack

- Desktop: Wails v2; Go backend; React/TypeScript frontend.
- UI: Tailwind, react-window, paperlike design from `DESIGN.md`.
- DB: SQLite via go-sqlite3, WAL mode, `PRAGMA cache_size=10000`.
- Imports: Obsidian vault via fsnotify read-only import; PDF via pdfcpu.
- API docs: Swaggo (`swag` + `http-swagger`) for backend contract inspection when local API surfaces are exposed.
- Logging: log/slog + lumberjack rotation + Wails logger adapter.

## Scope

Implement:

- Wails app scaffold and Windows launch path.
- Workspace create/open.
- SQLite schema, migrations, indexes, app settings.
- Create generic review tables (`review_items`, `review_logs`) now so future flashcard and note scheduling can reuse one backend without schema churn.
- Manual note creation/edit/delete — core note CRUD in the app.
- Obsidian Markdown import — import-only, never write back.
- PDF import — copy internally; originals are not watched.
- Virtualized note list, note editor, manual tags.
- Markdown/TXT/JSON/Anki/PDF export.
- All notes remain Markdown and hand-editable after import/export.
- If supplemental KB storage exists later, it lives in Settings and is not part of the core note list.
- Slides export is out of Phase 1; keep the data model export-friendly for later.
- Import/export progress via async Wails events.

Do not implement: Ollama, model downloads, AI summaries, flashcards, user-facing FSRS behavior, quiz/review history, Notion, BYOK, licensing/payments, OCR, cloud TTS, bidirectional sync, macOS/Linux packaging.

## Architecture Rules

- Sync Wails bindings only for operations under 50ms.
- Imports, exports, file scans, migrations, and parsing run async and stream progress through Wails events.
- Worker pool capped at `runtime.NumCPU()`.
- fsnotify is incremental: reindex only changed files.
- SQLite writes use transactions; long imports batch writes.
- React lists use virtualization; async UI uses skeleton/loading states.

## Security

- SQLite DB, WAL, and SHM live in user-scoped app data and must not be world-readable.
- All SQL uses parameterized statements. Never concatenate user input into SQL.
- Canonicalize paths; reject `..`, symlink escape, and writes outside chosen destinations.
- Markdown/PDF imports are untrusted; sanitize before render; reject `<script>`, `javascript:` URIs, executable content.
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
- PDF import: copies internally; original is not watched.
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
4. Import one PDF.
5. Edit a note and add a tag.
6. Export Markdown.
7. Restart and confirm data persists.
8. Inspect logs for no note content/secrets.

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
