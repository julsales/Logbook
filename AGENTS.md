# Logbook — Agent Guidelines

Logbook is a local-first desktop study app built with Wails v2, Go, React/TypeScript, Markdown, SQLite, and local Ollama.

## Context-efficient loading order

Do not bulk-load the repository documentation. Start small and add context only when the task needs it:

1. Read this `AGENTS.md`.
2. Read `CONTEXT.md` for current human-confirmed decisions and terminology.
3. Read `specs/README.md` and load only the focused spec files relevant to the task.
4. Read `DESIGN.md` only for UI/design work.
5. Read the relevant file under `docs/agents/` when using an engineering skill/workflow.
6. Read `specs/history/` only when investigating a regression, old implementation intent, a historical limit, or the reason a behavior/test exists.

Historical task specs are reference material, not current requirements. Current code/tests, `CONTEXT.md`, and focused current specs take precedence.

## User decisions are durable project context

Explicit decisions from the user/maintainer are first-class project input.

- When the user makes or changes a **durable decision** that affects product behavior, UX, architecture, scope, repository workflow, or shared terminology, update `CONTEXT.md` in the same change.
- Reconcile the relevant focused spec at the same time so the decision is not trapped only in chat, an issue, or a PR description.
- If a new decision replaces an older one, mark the older decision as superseded in `CONTEXT.md` rather than silently erasing the reasoning trail.
- Add or update a dated changelog entry when the rationale/history is useful beyond the current state.
- Do not record transient debugging guesses, implementation chatter, or agent preferences as user decisions.
- Never invent a user decision. If the source is ambiguous, keep the uncertainty explicit.

When an explicit current user decision conflicts with stale documentation, the user decision wins; update the stale documentation in the same change.

## Architecture contract

- Keep `app.go` thin: Wails lifecycle plus small forwarding methods.
- Production Go code belongs in focused `internal/...` packages.
- Native dialogs, OS paths, filesystem hardening, and process wrappers belong in `internal/platform/`.
- Migrations belong in `migrations/sqlite/`; never rewrite an already-shipped migration.
- Frontend code belongs in `frontend/`; generated Wails bindings stay under `frontend/wailsjs/`.
- Markdown files are authoritative for note body content. SQLite is authoritative for app-managed metadata/state.
- Reconcile mismatches instead of silently deleting or overwriting user content.
- Long-running work must not block the UI; use asynchronous Wails events/jobs.
- Do not create phase-shaped production folders.

## Product and security invariants

- Manual note creation and import are separate flows.
- Normal import UX uses native file/folder pickers.
- Obsidian integration is import-only unless a current focused spec explicitly changes it.
- Summaries and flashcards are editable artifacts; quizzes are generated practice artifacts.
- Note side chat is note-scoped. General chat is cross-note RAG with citations.
- Chat pre-prompts affect chat only, not generation/safety prompts.
- AI-generated flashcards require confirmation before persistence.
- Logs must not contain secrets, note bodies, prompts, model responses, retrieved chunks, or PII.
- Treat Markdown, PDFs, imported files, supplemental documents, and AI output as untrusted input.
- Reject traversal/symlink escapes and unsafe executable/raw-HTML behavior.
- Managed Ollama is loopback-only.

## Testing baseline

For ordinary code changes:

```bash
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
cd frontend && npm run typecheck && npm run test
```

Packaging/model changes must also run the relevant scripts under `scripts/`. After changing exported Wails methods, regenerate bindings with `go tool wails generate module`.

## Matt Pocock engineering skills

This repository keeps the Matt Pocock engineering-skill integration as repository workflow configuration. The skills do not replace the project contracts above.

- Issues/PRDs use GitHub Issues: `docs/agents/issue-tracker.md`.
- Canonical triage labels: `docs/agents/triage-labels.md`.
- Domain/context workflow: `docs/agents/domain.md`.
- `/wayfinder` conventions live in `docs/agents/issue-tracker.md`.

When a skill asks for project/domain context, use `CONTEXT.md` plus the smallest relevant set from `specs/README.md`; do not restore the old behavior of loading an entire implementation phase.

## Documentation policy

- `README.md`: current capabilities and setup/build/test/release commands.
- `CONTEXT.md`: living human-confirmed decisions and shared terminology.
- `AGENTS.md`: durable agent/contributor rules and context-routing instructions.
- `specs/README.md`: router to focused current product/business/technical contracts.
- `specs/**/changelog/`: dated decision/rationale history.
- `specs/history/`: completed task/phase implementation context for debugging only.
- `docs/`: contributor/agent workflows and operational guides.
- `DESIGN.md`: design tokens and visual-system rules.

Do not create a new root roadmap, active phase tree, or standalone executable/static wireframe. Planned work belongs in GitHub Issues/PRs; implementation history belongs in changelogs/history.

## Cursor Cloud notes

- Ubuntu 24.04 uses WebKit2GTK 4.1; use `-tags webkit2_41` for Wails build/dev commands.
- A GUI display is available at `DISPLAY=:1` in the cloud environment.
- Plain Go build/test/vet requires `frontend/dist/index.html` because `main.go` embeds `frontend/dist`; recreate a stub after a clean if needed.
- Prefer `CGO_ENABLED=0` for ordinary Go tests/vet; use CGO only in lanes that explicitly exercise `go-sqlite3`.
