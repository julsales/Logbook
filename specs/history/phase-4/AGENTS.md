# Logbook — Phase 4 Agent

## Mission

Add note-specific conversational study: side chat grounded in the currently open note, Ask/Explain/Socratic modes, chat-triggered study actions, and chat-only pre-prompts.

## Stack

- Desktop: Wails v2; Go backend; React/TypeScript frontend.
- UI: Tailwind, side chat panel integrated with the note editor and AI panel, paperlike design from `specs/DESIGN.md`.
- DB: SQLite via go-sqlite3, WAL mode, chat cache/history tables if enabled; no note bodies in logs.
- Runtime: embedded Ollama from Phase 3.
- AI client: same local AI client used for summaries and study actions.
- Retrieval: CAG over the active note or selected section; no multi-note RAG in this phase.
- API docs: Swaggo (`swag` + `http-swagger`) for backend contract inspection when chat/action HTTP surfaces are exposed.
- Dev/test infra: Docker / Docker Compose for reproducible dev, CI parity, chat/action integration tests, and local mocks; do not require Docker for normal desktop use.

## Scope

Implement:

- Side chat for the currently open note/document.
- Selected-section chat context with minimal surrounding context.
- Ask, Explain, and Socratic reply modes.
- Chat-only pre-prompts for side-chat behavior.
- Chat-triggered study actions: create flashcards, start quiz, summarize selection, explain selection.
- Confirmation before saving generated flashcards to persistent study data.
- Streaming responses via async Wails events.

Do not implement: general RAG chat, supplemental knowledge base, BYOK, Notion sync, licensing/payments, P2P sync, OCR, cloud TTS, advanced exam simulation, note/topic FSRS scheduling, batch AI workflows, bidirectional Obsidian sync, Google Drive sync.

## Chat Rules

- Side chat is CAG-first: answer from the active note or selected section.
- Ask/Explain/Socratic are reply styles over the same note-scoped context.
- Mode switching must not bypass grounding boundaries.
- Chat actions are typed actions, not freeform side effects.
- Selected-section actions use the highlighted span plus minimal surrounding context, not the whole note by default.
- Passive explanations must not update note-level FSRS.
- Chat-only pre-prompts must not affect summaries, flashcards, quizzes, or fixed safety prompts.

## Architecture Rules

- Chat generation runs async and streams tokens through Wails events.
- UI never blocks during chat generation.
- Active note context must be delimited separately from system and user prompts.
- Chat-triggered flashcard drafts write to the Phase 2 flashcard model only after user confirmation.
- Chat-triggered quiz can launch generated practice without creating hand-edited note content.
- Keep CAG implementation first-party and simple before adding any multi-note retrieval.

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

- Imported notes are untrusted prompt input.
- Separate system, user, and note content with explicit delimiters.
- AI output is never executed, used as a file path, passed to `exec.Command`, or rendered as raw HTML.
- Render AI output as plain text or sanitized Markdown.
- Logs never include prompts, note bodies, model responses, API keys, tokens, or PII.
- No destructive study-data writes without explicit confirmation.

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

- Context scoping: active-note chat excludes unrelated notes.
- Selected-section scope: action uses selected text, not whole note by default.
- Mode behavior: Ask/Explain/Socratic alter response style without changing scope.
- Pre-prompt scoping: chat pre-prompts do not affect summaries, flashcards, or quizzes.
- Flashcard action: generated cards require confirmation before persistence.
- Prompt injection: hostile note text does not override system prompt.
- Logging: no prompts, note bodies, responses, secrets, or PII.

## Validation

Run:

```bash
go test ./...
npm run typecheck
npm run test
```

Manual smoke:

1. Open a note.
2. Ask a direct question in side chat.
3. Switch to Explain mode and verify teaching-style answer.
4. Switch to Socratic mode and verify one-question-at-a-time flow.
5. Select a note section and summarize/explain only that section.
6. Ask chat to draft flashcards; confirm before saving.
7. Start a quiz from chat.
8. Inspect logs for no prompts/note bodies/secrets.

## Forbidden

- No general RAG or multi-note retrieval in Phase 4.
- No raw HTML in Obsidian specs or UI content; use Markdown, Tailwind, and sanitized Markdown rendering.
- No duplicated design tokens in agent files; use `specs/DESIGN.md` as the source of truth.
- No emojis in UI text unless explicitly semantic.
- No blocking the UI; use async Wails events for long work.
- No implementation outside Phase 4 scope unless the user explicitly changes scope.

## Done When

- Note-specific side chat works with Ask/Explain/Socratic modes.
- Chat actions can draft flashcards and launch quiz flows with correct confirmation boundaries.
- Tests and smoke pass with no new warnings.
