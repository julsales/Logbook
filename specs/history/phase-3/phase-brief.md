# Logbook — Phase 3 Agent

## Mission

Add the first local AI study layer: embedded Ollama, hardware detection, model download, summaries, AI panel, and note-scoped AI study actions without expanding into general RAG or commercial workflows yet.

## Stack

- Desktop: Wails v2; Go backend; React/TypeScript frontend.
- UI: Tailwind, paperlike design from `specs/DESIGN.md`, async Wails event-driven progress surfaces.
- DB: SQLite via go-sqlite3, WAL mode, cache tables for summaries and AI study artifacts.
- Runtime: bundled Ollama binary spawned by Go as a child process.
- AI client: unified OpenAI-compatible interface for embedded Ollama.
- Models: official Ollama library only; recommended chat model + `nomic-embed-text`.
- Hardware detection: OS RAM + NVIDIA VRAM; filter the official Ollama catalog by estimated load and prefer tool-calling models.
- API docs: Swaggo (`swag` + `http-swagger`) for backend contract inspection when AI/runtime HTTP surfaces are exposed.
- Dev/test infra: Docker / Docker Compose for reproducible dev, CI parity, AI-runtime mocks, and lifecycle integration tests; do not require Docker for normal desktop use.

## Scope

Implement:

- Ollama extract/spawn/health-check/shutdown lifecycle.
- Model allowlist and hardware-based recommendation.
- Automatic `ollama pull` for selected model + `nomic-embed-text`, with progress events.
- Local summaries cached in SQLite.
- AI panel / drawer for summary and study actions.
- Note-scoped AI actions such as summarize current note, summarize selection, explain selection, and draft flashcards without changing the Phase 2 flashcard schema.
- PDF knowledge-base import for local AI workflows; imported PDFs stay outside the editable note list and become AI-consumable reference material once the local AI layer exists.
- Real Anki `.apkg` export generation, replacing the Phase 1 TSV-only compatibility export.
- Graceful disable path when no local AI backend is ready.

Do not implement: general RAG chat, BYOK, Notion sync, licensing/payments, P2P sync, OCR, cloud TTS, advanced exam simulation, note/topic FSRS scheduling, batch AI workflows, bidirectional Obsidian sync, Google Drive sync.

## Architecture Rules

- User must never open a terminal or manually download models for the default flow.
- Ollama runs as child process; health-check before enabling AI.
- Model downloads/generation run async and stream Wails events; UI never blocks.
- Models cache under app data; do not re-download existing models unless version policy requires it.
- System prompt is fixed in MVP, not user-editable.
- If no Ollama is available, disable AI with a clear message; the app still works.
- Summaries regenerate only on demand or content change.
- Keep prompts separate from imported content to reduce prompt injection risk.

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

- Ollama must bind to `127.0.0.1`; reject/warn on `0.0.0.0`.
- Validate port `11434` is actually Ollama before requests.
- Download only allowlisted official Ollama models; no arbitrary GGUF URLs.
- Model names come from allowlist, not raw user input.
- Imported documents are untrusted prompt input; separate system/user/imported content with delimiters.
- AI output is never executed, used as a file path, passed to `exec.Command`, or rendered as raw HTML.
- Render AI output as plain text or sanitized Markdown.
- Logs never include prompts, note bodies, model responses, tokens, or PII.
- If invoking bundled Ollama, use fixed executable path and allowlisted args only.
- Refuse to exec a bundled Ollama binary that is a symlink, not a regular file, or that resolves outside the app-data ollama directory. Restrict the ollama directory, binary, and models directory to the current user before spawn. ModelsDir must stay under the app-data models directory (no symlink escape).
- Ollama child process must not run elevated/admin and must shut down gracefully.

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

- Hardware recommendation: catalog models that fit VRAM/RAM, sorted by tool-calling rank.
- Model allowlist: rejects unknown IDs and arbitrary GGUF URLs.
- Ollama lifecycle: spawn, health-check, ready, graceful shutdown.
- Endpoint validation: rejects non-Ollama process on 11434.
- Download progress: `ollama pull` progress becomes Wails events.
- Cache: existing summaries are not recomputed unnecessarily.
- Summary generation: output is saved and editable.
- Logging: no prompts, note bodies, secrets, tokens, or PII.

## Validation

Run:

```bash
go test ./...
npm run typecheck
npm run test
```

Manual smoke:

1. Launch with empty model cache.
2. Detect hardware.
3. Accept recommended model.
4. Watch model download complete.
5. Generate a summary from one note.
6. Regenerate the summary on demand.
7. Trigger one note-scoped AI action from the AI panel.
8. Restart and confirm cached outputs persist.
9. Inspect logs for no prompts/note bodies/secrets.

## Forbidden

- No raw HTML in Obsidian specs or UI content; use Markdown, Tailwind, and sanitized Markdown rendering.
- No duplicated design tokens in agent files; use `specs/DESIGN.md` as the source of truth.
- No emojis in UI text unless explicitly semantic.
- No blocking the UI; use async Wails events for long work.
- No implementation outside Phase 3 scope unless the user explicitly changes scope.

## Done When

- Embedded Ollama default flow is automatic.
- Hardware recommendation, model download, summaries, and note-scoped AI study actions work.
- Tests and smoke pass with no new warnings.
