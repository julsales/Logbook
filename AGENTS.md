# Logbook — Universal Agent Rules

> Your paperlike study log. Import notes, make them editable, and turn them into local-first study loops.

## Loading Order

Agents working on Logbook must load files in this order:

1. `AGENTS.md` — this universal contract
2. The active phase file:
   - Phase 1: `specs/agents/phase-1/AGENTS.md`
   - Phase 2: `specs/agents/phase-2/AGENTS.md`
   - Phase 3: `specs/agents/phase-3/AGENTS.md`
   - Phase 4: `specs/agents/phase-4/AGENTS.md`
   - Phase 5: `specs/agents/phase-5/AGENTS.md`
3. Consolidated spec sections only when needed for the task
4. `wireframe/index.html` for new UI layout, then `DESIGN.md` for tokens

## Active Build Phase

**Current phase:** Phase 5 — General RAG Chat

Phase 4 note-specific side chat is complete; Phase 5 adds cross-note general chat (RAG), citations, and supplemental KB retrieval.

Update this line and `specs/agents/index.md` when moving phases.

## Source of Truth

- Product/business rules: `specs/business-rules/consolidated.md`
- Features and roadmap: `specs/features/consolidated.md`
- Technical architecture: `specs/technical/consolidated.md`
- Repository/package structure: `specs/technical/consolidated.md` → `1.0 Repository Structure Conventions`
- Design tokens and visual system: `DESIGN.md`
- UI layout for new surfaces: `wireframe/index.html` first, then `DESIGN.md` tokens
- Agent loading map: `specs/agents/index.md`

If files disagree, prefer the consolidated spec for that domain. For new UI, prefer `wireframe/index.html` over ad-hoc layouts. Patch stale agent notes instead of copying large spec sections.

## Universal Build Contract

- Desktop app: Wails v2, Go backend, React/TypeScript frontend, Tailwind UI.
- API/documentation: Swaggo (`swag` + `http-swagger`) for generated OpenAPI/Swagger docs when backend HTTP surfaces need inspection or contract validation.
- Dev/test infra: Docker / Docker Compose for reproducible local development, CI parity, integration tests, and packaging checks; Docker is not an end-user runtime dependency.
- Database: SQLite via go-sqlite3, WAL mode, migrations, parameterized SQL only.
- Content model: notes are Markdown and remain hand-editable after import/export. SQLite is app-managed internal state stored under user-scoped app data, not a user-editable primary content format.
- Split source of truth: Markdown files are authoritative for note body content; SQLite is authoritative for app-managed state, indexes, flashcards, reviews, FSRS scheduling, AI caches, and settings. Reconcile mismatches instead of silently deleting or overwriting data.
- UI must never block. Long work uses async Wails events.
- Design tokens live only in the root `DESIGN.md`.
- New UI follows `wireframe/index.html` for layout and chrome. `DESIGN.md` supplies tokens only. Do not invent a different Settings, sidebar, or page structure for a new feature.
- Phase files are standalone execution instructions and repeat their own security, TDD, validation, and forbidden rules.

## Durable Product Invariants

- Manual note creation is distinct from importing existing files.
- Normal import UX uses native file/folder pickers; do not require users to type raw filesystem paths for standard imports.
- Obsidian sync is import-only until explicitly moved into a later phase.
- Summaries and flashcards are editable artifacts.
- Quizzes are generated practice artifacts; users retake/regenerate instead of hand-editing quiz attempts.
- Side chat is note-specific CAG. General chat is cross-note RAG and belongs later.
- Chat pre-prompts affect chat only, not summaries, flashcards, quizzes, or safety prompts.
- FSRS flashcards are the first user-facing scheduling layer. Note/topic scheduling is expansion scope.
- Generic review tables may exist in Phase 1, but user-facing FSRS starts in Phase 2.
- Notion, P2P sync, licensing/payments, BYOK, OCR, note-level FSRS, and advanced analytics are not blockers for the first shippable local MVP.

## Coding Practices

- Write idiomatic Go: simple, readable, explicit, and easy to scan.
- Avoid clever abstractions, hidden magic, reflection-heavy shortcuts, and framework-style indirection unless there is a clear, tested reason.
- No god/master classes, giant service objects, or catch-all managers. Split behavior by responsibility and keep modules small.
- Keep boundaries clean: UI components do UI, Go services coordinate use cases, repositories own persistence, adapters wrap external tools, and domain logic stays testable without Wails or the filesystem.
- Prefer small interfaces at package boundaries; do not create interfaces before there are real consumers.
- Prefer plain structs, clear function names, explicit error handling, and table-driven tests.
- Do not bury business rules inside React components, SQL migrations, global state, or event handlers.
- Keep generated code, Wails bindings, Swagger docs, migrations, and handwritten domain code separated.
- Follow the repository/package structure in `specs/technical/consolidated.md` section `1.0 Repository Structure Conventions`; keep Wails root files at repo root, production Go code under focused `internal/...` domain packages, frontend code under `frontend/`, and migrations under `migrations/sqlite/`.
- `app.go` stays thin: only the `App` struct, Wails lifecycle hooks, and one-line forwarding methods. Logger factory, Wails↔️slog adapter, and cross-cutting lifecycle infrastructure belong in `internal/app/`.
- Keep native dialogs, OS paths, and process-management wrappers in `internal/platform/`; do not add feature-specific binding files at repo root.
- Put generic review/FSRS scheduling logic in `internal/review/` so `review_items` / `review_logs` stay reusable for flashcards now and notes/topics later. Do not bury the scheduler inside `internal/flashcards/`.
- Unit tests live beside source files as `*_test.go`; top-level `tests/integration/` is for integration/e2e tests only.
- Do not create phase-shaped production folders such as `internal/phase1`, `internal/phase2`, or `frontend/src/phase3`; phases belong only in `specs/agents/phase-*/AGENTS.md`.

## Maintainability  




- Keep shared UI primitives and utility classes reusable. If a style or class name string appears in multiple components, extract it to `frontend/src/components/classes.ts` or a named CSS utility class instead of duplicating literal strings.
- Optimize for future contributors reading the code six months later, not for minimizing line count today.
- Keep files focused. If a file mixes UI, persistence, domain rules, and external IO, split it before adding more behavior.
- Keep public APIs narrow and documented with short comments when intent is not obvious from names.
- Prefer composition and explicit data flow over global state, implicit singletons, hidden registries, or package init side effects.
- Every non-trivial behavior needs nearby tests that describe the rule, edge cases, and failure modes.
- When adding a feature, update the relevant spec, migration notes, tests, and developer docs in the same change.
- Leave code better than found: remove dead paths, stale TODOs, duplicated helpers, and misleading names as part of nearby work.
- Do not accept cyclic package dependencies, cross-layer imports, or UI-to-database shortcuts for convenience.

## Security Baseline

- SQLite DB, WAL, and SHM live in user-scoped app data and must not be world-readable.
- Logs never contain API keys, tokens, note bodies, prompts, model responses, or PII.
- Markdown/PDF/imported files are untrusted input; sanitize before rendering.
- Reject `<script>`, `javascript:` URIs, executable content, path traversal, and symlink escape.
- AI output is never executed as code, used as a file path, passed to `exec.Command`, or rendered as raw HTML.
- Ollama binds to `127.0.0.1`; reject `0.0.0.0` bindings.
- BYOK/license/Notion secrets, if added later, must be encrypted at rest via DPAPI/keychain.
- Never run Logbook elevated/admin. Do not disable the WebView2 sandbox.

## Testing Baseline

- Use strict RED-GREEN-REFACTOR as defined in each phase file.
- Go: `go test ./...`.
- Frontend: `npm run typecheck` and `npm run test`.
- SQLite: migration tests verify schema and indexes.
- CI target: `go vet`, `golangci-lint`, and `tsc --noEmit` on every commit.
- Linux CGO path/SQLite job mirrors the Windows lane (`internal/platform`, workspace, integration). Both lanes run `scripts/test-model-pull.sh` (loopback Ollama `/api/pull`, no real model weights).
- Pull requests build `Logbook-x86_64.AppImage` on Ubuntu 22.04 and smoke it on Ubuntu 24.04 plus Debian, Fedora, Arch, openSUSE, and a KDE portal image. Pull requests also build the Windows NSIS installer and smoke `logbook.exe`. Pushes to `main` skip those package jobs. Version tags `v*.*.*` run the Release workflow and publish a GitHub Release.
- Per-phase required tests and smoke tests live in the active phase file.

## Roadmap Summary

- **Phase 1 — Local Note Foundation:** app shell, workspace, SQLite, manual note CRUD, Obsidian/TXT import, optional PDF import, note editor, tags, exports, review schema.
- **Phase 2 — Flashcards + FSRS Study Loop:** editable flashcards, due queue, FSRS review, review history, basic quiz/practice.
- **Phase 3 — Local AI Study Tools:** embedded Ollama, hardware detection, model download, summaries, AI panel, note-scoped AI actions.
- **Phase 4 — Note-Specific Chat:** CAG side chat, Ask/Explain/Socratic modes, chat-triggered study actions.
- **Phase 5 — General RAG + Expansion:** cross-note RAG, supplemental KB, citations, and approved expansion work only after the core loop is stable.

## Agent skills

These engineering-skill settings supplement the project instructions above. Before using a skill, continue following the loading order in this file and load the active phase instructions from `specs/agents/phase-*/AGENTS.md`.

### Issue tracker

Issues and PRDs are tracked in GitHub Issues for `julsales/Logbook`. See `docs/agents/issue-tracker.md`.

### Triage labels

Triage uses the canonical `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, and `wontfix` labels. See `docs/agents/triage-labels.md`.

### Domain docs

Domain documentation uses a single-context layout. Project and phase instructions remain under `specs/agents/`. See `docs/agents/domain.md`.

## Forbidden

- No raw HTML in Obsidian specs or UI content. Use Markdown, Tailwind, and sanitized Markdown rendering.
- No duplicated design tokens in agent files.
- No emojis in UI text unless explicitly semantic.
- No blocking the UI.
- No feature implementation outside the active phase unless the user explicitly changes scope.
- No stale copied spec blocks. Keep phase files concise and patch drift immediately.

## Cursor Cloud specific instructions

Standard commands (dev/test/build/bindings) live in `README.md`; only the non-obvious cloud gotchas are captured here. Dependency install and the GUI system libraries (GTK3, WebKit2GTK, Xvfb) are handled by the environment (update script + VM snapshot), so they are not repeated here.

- **WebKit build tag is required.** Ubuntu 24.04 ships WebKit2GTK **4.1** (not 4.0), so plain `go tool wails build` / `go tool wails dev` fail to find `webkit2gtk-4.0`. Always pass the `webkit2_41` build tag: `go tool wails dev -tags webkit2_41` and `go tool wails build -tags webkit2_41`.
- **A display is available at `DISPLAY=:1` (X11).** Export it before launching the GUI (`export DISPLAY=:1`). The native window renders there; `libEGL ... DRI3` warnings on startup are harmless (software-rendering fallback).
- **`wails dev` does not work here; build and run the binary instead.** Wails proxies everything to Vite, and Vite's SPA fallback swallows `/wails/ipc.js` and `/wails/runtime.js`, so `window.go` is never defined: the browser at `:34115` dies on `Cannot read properties of undefined (reading 'main')` and the native dev window renders blank (`@vitejs/plugin-react can't detect preamble`). Do not trust `:34115`. `go tool wails build -tags webkit2_41` takes about 18s, and `./build/bin/logbook` has real bindings and real workspace data.
- **Driving and capturing the GUI without a browser.** `xdotool` and `ffmpeg` are installed. `xdotool search --name "^logbook$"` finds the window (skip the 10x10 decoy), then `xdotool windowsize/windowmove/mousemove/click/type/key` drives it. Note that `xdotool getwindowgeometry` reports the *client* origin, which sits below the window manager titlebar, so grab with that offset: `ffmpeg -f x11grab -video_size 1400x960 -i :1+2,85 -frames:v 1 out.png`. Capturing from `0,0` silently clips the bottom of the app, which looks like missing UI.
- **`go` commands need the embed target.** `go build`/`go test`/`go vet` compile `//go:embed all:frontend/dist` in `main.go` and fail if `frontend/dist/index.html` is missing. The update script stubs it; `wails dev`/`wails build` overwrite it with the real build. Recreate the stub (`mkdir -p frontend/dist && touch frontend/dist/index.html`) if you ever clean `frontend/dist`.
- **Pure-Go tests/vet:** run Go with `CGO_ENABLED=0` (matches CI; uses the `modernc.org/sqlite` fallback so no C toolchain/display is needed). Use `CGO_ENABLED=1` only for the `-race` lane against `go-sqlite3`.
- **Where data lands at runtime:** note bodies are Markdown files inside the chosen workspace folder (created via a native GTK folder picker), while titles/tags/indexes live in SQLite at `~/.config/Logbook/workspace.sqlite3`. WebView storage (unrelated to app data) is under `~/.local/share/logbook-dev-linux-amd64/`.
