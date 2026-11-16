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
- ML-track code is kept apart: Go packages under `internal/ml/`, Wails methods in `app_ml.go`, frontend under `frontend/src/ml/`, offline commands in `cmd/logbook-ml/`. Core packages must not import `internal/ml/`. Model training, its data, MLflow, the ML dashboard and the course docs live in the `Logbook-Team/Logbook-ML` repository; here the app runs the trained models (inference in Go) and packs them for download. Do not add training code, training data or Python ML dependencies to this repository, and never make Logbook-ML depend on this one. Rule of thumb: code that runs in the app or needs the app's code stays here; code that trains a model, evaluates a model on its own (for example the Socratic model against its base, RF10) or only reads result files goes to Logbook-ML. Examples and the model handoff flow are in [`docs/ml.md`](docs/ml.md).

## Engineering workflow and maintainability

### Branch naming

- Never use the name of an AI tool or coding agent in branch names or pull request titles: no `codex`, `claude`, `cursor`, `copilot`, or any similar tool name, as a prefix or anywhere else. Use descriptive names with prefixes such as `feat/`, `fix/`, or `docs/` when appropriate.

### Commits and pull requests

- Follow [Conventional Commits](https://www.conventionalcommits.org/) in English for commit messages and pull request titles: `type(scope): summary`, imperative mood, lowercase type, no trailing period, subject up to about 72 characters. Types: `feat`, `fix`, `docs`, `refactor`, `test`, `build`, `ci`, `chore`, `perf`. Examples: `feat(ml): pack the ENEM model for download`, `fix(enem): keep ledor-flagged questions on import`, `docs(ml): document the repository split`.
- Add a body when the why is not obvious from the subject: what changed and why, wrapped at 72 characters.
- Do not add `Co-Authored-By`, "Generated with" or session-link trailers, and never name an AI tool or coding agent in commit messages or pull request titles and descriptions.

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
- Summaries and flashcards are editable artifacts; quizzes are generated practice artifacts.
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
- `CONTEXT.md`: living human-confirmed decisions and shared terminology.
- `AGENTS.md`: durable agent/contributor rules and context-routing instructions.
- `specs/README.md`: router to focused current product/business/technical contracts.
- `specs/**/changelog/`: dated decision/rationale history.
- `specs/history/`: completed task/phase implementation context for debugging only.
- `docs/`: contributor/agent workflows and operational guides.
- `DESIGN.md`: design tokens and visual-system rules.

Do not create a new root roadmap, active phase tree, or standalone executable/static wireframe. Planned work belongs in Linear work items and their synced GitHub issues/PRs; implementation history belongs in changelogs/history.

## Cursor Cloud notes

- Ubuntu 24.04 uses WebKit2GTK 4.1; use `-tags webkit2_41` for Wails build/dev commands.
- A GUI display is available at `DISPLAY=:1` in the cloud environment.
- Plain Go build/test/vet requires `frontend/dist/index.html` because `main.go` embeds `frontend/dist`; recreate a stub after a clean if needed.
- Prefer `CGO_ENABLED=0` for ordinary Go tests/vet; use CGO only in lanes that explicitly exercise `go-sqlite3`.
