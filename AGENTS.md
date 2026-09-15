# Logbook — Agent Guidelines

Logbook is a local-first desktop study app built with Wails v2, Go, React/TypeScript, and SQLite. Note bodies remain editable Markdown files; SQLite stores app-managed state such as tags, review data, AI caches, retrieval indexes, and settings.

## What to read

Use the smallest set of documents needed for the task:

1. `AGENTS.md` — repository-wide engineering rules.
2. `README.md` — current capabilities, setup, test, build, and release commands.
3. Durable specs only when the task touches that domain:
   - `specs/business-rules/consolidated.md` — product and data rules.
   - `specs/features/consolidated.md` — feature behavior and product scope.
   - `specs/technical/consolidated.md` — architecture and repository conventions.
4. `DESIGN.md` for design tokens and visual-system rules.
5. `docs/README.md` for contributor and operational documentation.

Do not treat old plans, implementation-phase notes, PR descriptions, or Git history as current requirements. When documentation disagrees with tested production behavior, verify the code and update the durable spec in the same change.

## Architecture contract

- Keep `app.go` thin: Wails lifecycle plus small forwarding methods.
- Production Go code belongs in focused `internal/...` packages.
- Native dialogs, OS paths, filesystem hardening, and process wrappers belong in `internal/platform/`.
- Migrations belong in `migrations/sqlite/`; never rewrite an already-shipped migration.
- Frontend code belongs in `frontend/`; generated Wails bindings stay under `frontend/wailsjs/`.
- Markdown files are authoritative for note body content. SQLite is authoritative for app-managed metadata and state.
- Reconcile mismatches instead of silently deleting or overwriting user content.
- Long-running work must not block the UI; use asynchronous Wails events/jobs.
- Avoid phase-shaped production folders such as `internal/phaseX` or `frontend/src/phaseX`.

## Maintainability

- Prefer small, explicit Go APIs and focused React components.
- Keep business rules out of React event handlers, SQL migrations, and global state.
- Split files when UI, persistence, domain logic, and external I/O begin to mix.
- Reuse shared UI primitives and classes instead of duplicating literal class strings.
- Keep public interfaces narrow; add comments where intent is not obvious.
- Every non-trivial behavior needs nearby tests covering success, edge cases, and failure paths.
- Remove dead paths, stale TODOs, obsolete docs, duplicated helpers, and misleading names when working nearby.
- Do not introduce cyclic package dependencies or UI-to-database shortcuts.

## Security baseline

- SQLite DB/WAL/SHM and managed AI binaries live in user-scoped app data with restrictive permissions.
- Logs must not contain secrets, note bodies, prompts, model responses, or PII.
- Treat Markdown, PDFs, imported files, and retrieved text as untrusted input.
- Sanitize Markdown before rendering; reject `javascript:` URIs, executable content, path traversal, and symlink escapes.
- AI output must never be executed as code, interpreted as a filesystem path, or rendered as raw HTML.
- Managed Ollama binds to loopback only; never expose it on `0.0.0.0`.
- Do not run Logbook elevated and do not disable the WebView2 sandbox.

## Testing baseline

Run the checks relevant to the change. For a normal code change, the baseline is:

```bash
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
cd frontend && npm run typecheck && npm run test
```

Packaging changes must also run the matching scripts under `scripts/`. Model-download changes should run `scripts/test-model-pull.sh`; it uses a loopback stub and does not download real model weights.

After changing exported Wails methods, regenerate bindings with:

```bash
go tool wails generate module
```

## Product invariants

- Manual note creation and import are separate flows.
- Normal import UX uses native file/folder pickers rather than typed filesystem paths.
- Obsidian integration is import-only unless a durable spec explicitly changes that contract.
- Summaries and flashcards are editable artifacts.
- Quizzes are generated practice artifacts; users retake/regenerate them rather than editing attempts.
- Note side chat is note-scoped context. General chat uses cross-note retrieval and citations.
- Chat pre-prompts affect chat only, not summaries, flashcards, quizzes, or safety instructions.
- FSRS flashcards are the user-facing scheduling layer currently implemented.

## Documentation policy

Documentation has distinct responsibilities:

- `README.md`: what the app does now and how to build/run/test/release it.
- `AGENTS.md`: durable engineering constraints for coding agents and contributors.
- `docs/`: contributor workflows and operational guides.
- `specs/`: durable product/business/technical contracts, not task plans.
- `DESIGN.md`: design tokens and visual-system rules.

Do not create a second roadmap, phase plan, wireframe implementation, or copied architecture document. Prefer updating an existing canonical document. Completed implementation plans belong in Git history, not the active documentation tree.

## Cursor Cloud notes

- Ubuntu 24.04 uses WebKit2GTK 4.1; use `-tags webkit2_41` for Wails build/dev commands.
- A GUI display is available at `DISPLAY=:1` in the cloud environment.
- Plain Go build/test/vet requires `frontend/dist/index.html` because `main.go` embeds `frontend/dist`. Recreate a stub if a clean removed it.
- Prefer `CGO_ENABLED=0` for ordinary Go tests/vet; use CGO only for lanes that explicitly test the `go-sqlite3` path.

See `README.md` for normal development commands and `docs/README.md` for the documentation map.
