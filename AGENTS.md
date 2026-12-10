# Logbook — Agent Guidelines

Logbook is a local-first desktop study app built with Wails v2, Go, React/TypeScript, Markdown, SQLite, and local Ollama.

## Context-efficient loading order

Do not bulk-load the repository documentation. Start small and add context only when the task needs it:

1. Read this `AGENTS.md`.
2. Read `CONTEXT.md`: how to record decisions, and the terminology. List the decisions in force with `go run ./cmd/adr list` and open only the ADRs in `docs/decisions/` that the task touches.
3. Read `specs/README.md` and load only the focused spec files relevant to the task.
4. Read `docs/DESIGN.md` only for UI/design work.
5. Read the relevant file under `docs/agents/` when using an engineering skill/workflow.
6. Read `specs/history/` only when investigating a regression, old implementation intent, a historical limit, or the reason a behavior/test exists.

Historical task specs are reference material, not current requirements. Current code/tests, `CONTEXT.md`, and focused current specs take precedence.

## Decisions are ADRs

Explicit decisions from the user/maintainer are first-class project input ([0027](docs/decisions/0027-record-decisions-as-adrs.md)).

- A new durable decision (product behavior, UX, architecture, scope, repository workflow, or terminology) is a **new ADR** in `docs/decisions/`, created with `go run ./cmd/adr new "Title"` (next free number, from `docs/decisions/template.md`). There is no index to update: the ADR files are the index ([0055](docs/decisions/0055-the-decision-index-is-generated-from-the-adr-files.md)). If two PRs took the same number, `go run ./cmd/adr renumber <file>` fixes it.
- Never append history or long text to `CONTEXT.md`. A decision that changes gets a new ADR; mark the old one `Superseded by` the new one.
- Reconcile the affected focused spec in the same change.
- Never invent a user decision, and do not record debugging guesses or agent preferences. When an explicit current user decision conflicts with stale documentation, the user decision wins; fix the documentation in the same change.
- `go test ./tests/docs/` fails on a malformed ADR, a number used twice or a broken link. Gaps in the numbering are fine.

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
- ML model **training does not live in this repository.** Training, training data, MLflow, the ML dashboard, the course deliverables and the evaluation of the models on their own live in [Logbook-Team/Logbook-ML](https://github.com/Logbook-Team/Logbook-ML); never add them here, and never make Logbook-ML depend on this repository. What stays here is the app side of the two downloadable models (ENEM model, Socratic model): Go under `internal/ml/`, Wails methods in `app_ml.go`, UI in `frontend/src/ml/`, and `cmd/logbook-ml/` for offline steps that need the app's code. Core packages must not import `internal/ml/`. Which repository a change belongs in, with examples: [`docs/ml.md`](docs/ml.md). The training dataset is generated in Logbook-ML (`src/geracao/`), which is the source of the question-generation prompts ([0032](docs/decisions/0032-the-training-dataset-is-generated-in-logbook-ml.md)); this repository keeps only the app's runtime generator in `internal/ml/derived/` and reads the files Logbook-ML writes.

## Engineering workflow and maintainability

### Branches, commits and pull requests

- Branch names are English and descriptive, with a type prefix such as `feat/`, `fix/`, or `docs/`.

- Follow [Conventional Commits](https://www.conventionalcommits.org/) in English for commit messages and pull request titles: `type(scope): summary`, imperative mood, lowercase type, no trailing period, subject up to about 72 characters. Types: `feat`, `fix`, `docs`, `refactor`, `test`, `build`, `ci`, `chore`, `perf`. Examples: `feat(ml): pack the ENEM model for download`, `fix(enem): keep ledor-flagged questions on import`, `docs(ml): document the repository split`.
- Add a body when the why is not obvious from the subject: what changed and why, wrapped at 72 characters.
- Never use the name of an AI tool or coding agent (`codex`, `claude`, `cursor`, `copilot`, or any similar tool) in branch names, commit messages, or pull request titles and descriptions, and do not add `Co-Authored-By`, "Generated with" or session-link trailers.

### Test-driven development

- Use **RED-GREEN-REFACTOR** for non-trivial behavior changes and testable bug fixes.
- **RED:** first add the smallest test that fails for the missing behavior or reproduces the regression.
- **GREEN:** implement the smallest correct change that makes the test pass; do not broaden scope while the behavior is still red.
- **REFACTOR:** improve names, boundaries, duplication, and structure only while the relevant tests remain green.
- A testable bug fix must include a regression test. Pure documentation, generated-file refreshes, or changes that genuinely cannot be exercised by an automated test are exceptions; keep those exceptions narrow and explain the validation used instead.
- Tests should describe behavior, edge cases, and failure modes rather than mirror implementation details.

### Module and responsibility boundaries

- Organize code by stable domain/responsibility, not by implementation phase, screen, ticket, or arbitrary file size.
- Keep packages, modules, services, and components focused and cohesive. Split code when responsibilities or reasons to change diverge; do not create tiny files merely to reduce line count.
- Avoid god objects, catch-all managers, giant services, cyclic dependencies, cross-layer imports, and UI-to-database shortcuts.
- UI components own presentation/interactions; application services coordinate use cases; repositories own persistence; adapters wrap external tools/OS IO; domain rules should remain testable without Wails, React, or the filesystem where practical.
- Keep business rules out of React components, migrations, global state, and event handlers unless that layer is explicitly the contract owner.
- Prefer small interfaces at real boundaries. Do not introduce an interface or abstraction only because it might be useful later.
- Prefer explicit data flow, plain structs, clear functions, composition, and direct error handling over reflection-heavy helpers, hidden registries, implicit singletons, or framework-style indirection.

### Complexity control

- Keep cyclomatic complexity low. Do not let a function grow through repeated branching, deeply nested conditionals, or large switch trees when the behavior can be separated by responsibility.
- Prefer guard clauses/early returns, focused helper functions, table-driven dispatch, explicit state machines, and domain-specific types over nested `if`/`else` pyramids.
- If a function requires many independent branches to understand, test, or modify safely, refactor it before adding more branches.
- Do not trade readability for an arbitrary complexity score. No numeric cyclomatic-complexity threshold is canonical unless the repository adopts tooling that enforces one.
- Keep public APIs narrow and avoid leaking persistence, Wails, or external-tool details across domain boundaries.
- Reuse shared UI primitives/utilities instead of duplicating behavior or long class/style literals across components.
- Leave nearby code better than found: remove dead paths, stale TODOs, duplicated helpers, and misleading names when doing so is safe and covered by tests.

## Product and security invariants

- Manual note creation and import are separate flows.
- Normal import UX uses native file/folder pickers.
- Obsidian integration is import-only unless a current focused spec explicitly changes it.
- Summaries, flashcards and quizzes are editable artifacts; quiz attempts are practice records.
- Note side chat is note-scoped. General chat is cross-note RAG with citations.
- Chat pre-prompts affect chat only, not generation/safety prompts.
- AI-generated flashcards require confirmation before persistence.
- Logs must not contain secrets, note bodies, prompts, model responses, retrieved chunks, or PII.
- Treat Markdown, PDFs, imported files, supplemental documents, and AI output as untrusted input.
- Reject traversal/symlink escapes and unsafe executable/raw-HTML behavior.
- Managed Ollama is loopback-only.

## Testing baseline

The commands below validate the repository; they do not replace the RED-GREEN-REFACTOR workflow above.

For ordinary code changes:

```bash
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
cd frontend && npm run typecheck && npm run test
```

Layout changes must also pass `cd frontend && npm run test:responsive` (a real browser at four widths and both themes; a new screen is added to `frontend/responsive/screens.mjs`).

Packaging/model changes must also run the relevant scripts under `scripts/`. After changing exported Wails methods, regenerate bindings with `go tool wails generate module`.

## Matt Pocock engineering skills

This repository keeps the Matt Pocock engineering-skill integration as repository workflow configuration. The skills do not replace the project contracts above.

- Issues/PRDs use Linear, in the `Engineering` team: `docs/agents/issue-tracker.md`.
- Canonical triage labels: `docs/agents/triage-labels.md`.
- Domain/context workflow: `docs/agents/domain.md`.
- `/wayfinder` conventions live in `docs/agents/issue-tracker.md`.

When a skill asks for project/domain context, use `CONTEXT.md` plus the smallest relevant set from `specs/README.md`; do not restore the old behavior of loading an entire implementation phase.

## Documentation policy

- `README.md`: current capabilities and setup/build/test/release commands.
- `CONTEXT.md`: how to record decisions, plus shared terminology.
- `docs/decisions/`: one ADR per durable decision, including superseded ones; the files are the only index.
- `AGENTS.md`: durable agent/contributor rules and context-routing instructions.
- `specs/README.md`: router to focused current product/business/technical contracts.
- `specs/**/changelog/`: older dated rationale history; new decisions go to ADRs.
- `specs/history/`: completed task/phase implementation context for debugging only.
- `docs/`: contributor/agent workflows and operational guides; `docs/ml.md` says what lives here and what lives in Logbook-ML.
- `docs/DESIGN.md`: design tokens and visual-system rules.

Do not create a new root roadmap, active phase tree, or standalone executable/static wireframe. Planned work belongs in Linear work items and their synced GitHub issues/PRs; implementation history belongs in changelogs/history.

## Cursor Cloud notes

- Ubuntu 24.04 uses WebKit2GTK 4.1; use `-tags webkit2_41` for Wails build/dev commands.
- A GUI display is available at `DISPLAY=:1` in the cloud environment.
- Plain Go build/test/vet requires `frontend/dist/index.html` because `main.go` embeds `frontend/dist`; recreate a stub after a clean if needed.
- Prefer `CGO_ENABLED=0` for ordinary Go tests/vet; use CGO only in lanes that explicitly exercise `go-sqlite3`.
