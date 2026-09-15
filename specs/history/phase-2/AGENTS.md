# Logbook — Phase 2 Agent

## Mission

Add the first active-recall study loop: editable flashcards, manual flashcard management, FSRS flashcard scheduling, due queue, review history, and basic quiz/practice.

## Stack

- Desktop: Wails v2; Go backend; React/TypeScript frontend.
- UI: Tailwind, react-window where large study lists need virtualization, paperlike design from `specs/DESIGN.md`.
- DB: SQLite via go-sqlite3, WAL mode, flashcard tables + generic `review_items` / `review_logs` created in Phase 1.
- Scheduler: go-fsrs, 90% desired retention, ratings: Again / Hard / Good / Easy.
- API docs: Swaggo (`swag` + `http-swagger`) for backend contract inspection when review/study HTTP surfaces are exposed.
- Dev/test infra: Docker / Docker Compose for reproducible dev, CI parity, and study/review integration tests; do not require Docker for normal desktop use.

## Scope

Implement:

- Flashcard persistence model tied to notes.
- Editable flashcard CRUD: add, edit, delete, reorder.
- FSRS flashcard scheduling; generated or manual cards enter queue as `New`.
- Keep FSRS strictly at the flashcard layer; do not schedule whole notes/topics in this phase.
- Due-cards queue and review session flow.
- Review history using `review_logs`.
- Basic quiz/practice mode from the current note.
- Export-safe storage so later AI generation can write into the same flashcard model without schema churn.

Do not implement: Ollama lifecycle, summaries, chat, general RAG, BYOK, Notion sync, licensing/payments, OCR, cloud TTS, advanced exam simulation, FSRS note/topic scheduling, FSRS optimization, bidirectional Obsidian sync, Google Drive sync.

## Architecture Rules

- Review queue updates must be atomic: schedule update + review log write in one transaction.
- UI never blocks during review sessions; preload next due card.
- Flashcards remain hand-editable even after entering FSRS.
- Basic quiz results may be stored for history, but they do not auto-create note-level scheduling.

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

- All SQL uses parameterized queries.
- Review logs must not leak note bodies, answers, or user text beyond required metadata.
- Quiz/practice content is untrusted generated text and must be rendered as sanitized Markdown/text only.
- Logs never include secrets, note bodies, or raw generated outputs unless a redacted debug mode is explicitly enabled.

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

- Flashcards: CRUD and reorder persist correctly.
- FSRS: cards enter queue as `New`; four ratings supported.
- Review scheduling: due date and state update correctly after each rating.
- Review history: log row written for every completed review.
- Transactionality: schedule update and log write succeed/fail together.
- Logging: no secrets, note bodies, or raw generated outputs.

## Validation

Run:

```bash
go test ./...
npm run typecheck
npm run test
```

Manual smoke:

1. Launch app with existing notes and flashcards.
2. Open due queue.
3. Review several cards with different ratings.
4. Confirm next due dates change correctly.
5. Edit a reviewed card and confirm it remains valid.
6. Run a basic quiz from one note.
7. Restart and confirm review state/history persist.
8. Inspect logs for no secrets or note content.

## Forbidden

- No raw HTML in Obsidian specs or UI content; use Markdown, Tailwind, and sanitized Markdown rendering.
- No duplicated design tokens in agent files; use `specs/DESIGN.md` as the source of truth.
- No emojis in UI text unless explicitly semantic.
- No blocking the UI; use async Wails events for long work.
- No implementation outside Phase 2 scope unless the user explicitly changes scope.

## Done When

- Flashcards, FSRS review, due queue, review history, and basic quiz/practice work.
- Tests and smoke pass with no new warnings.
