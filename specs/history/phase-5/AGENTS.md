# Logbook — Phase 5 Agent

## Mission

Add cross-note general chat and carefully selected expansion features only after the local note, study loop, local AI, and note-specific chat are stable.

## Stack

- Desktop: Wails v2; Go backend; React/TypeScript frontend.
- UI: Tailwind, paperlike design from `specs/DESIGN.md`, async Wails event-driven indexing/chat progress surfaces.
- DB: SQLite via go-sqlite3, WAL mode, chunk index, embedding cache, supplemental KB manifest, optional chat cache.
- Runtime: embedded Ollama from Phase 3.
- AI client: same local AI client, with BYOK only if explicitly included.
- Retrieval: RAG over indexed Logbook notes using local embeddings and SQLite/sqlite-vec.
- Knowledge base: Settings-managed supplemental Markdown/TXT/PDF references for general chat only.
- API docs: Swaggo (`swag` + `http-swagger`) for backend contract inspection when general-chat or retrieval HTTP surfaces are exposed.
- Dev/test infra: Docker / Docker Compose for reproducible dev, CI parity, RAG/indexing integration tests, and local mocks; do not require Docker for normal desktop use.

## Scope

Implement only when earlier phases are stable:

- General AI chat over indexed note chunks.
- Source citations for retrieved notes/chunks where possible.
- Supplemental knowledge base for general chat RAG.
- Incremental chunking/embedding updates when notes change.
- Search/onboarding polish if explicitly prioritized.
- Optional BYOK or commercial groundwork only with explicit scope approval.

Do not implement by default: Notion sync, licensing/payments, P2P sync, OCR, cloud TTS, advanced exam simulation, note/topic FSRS scheduling, batch AI workflows, bidirectional Obsidian sync, Google Drive sync.

## RAG Rules

- General chat is RAG-first and cross-note; it is distinct from note-specific side chat.
- Supplemental KB entries are used only by general chat RAG and do not become regular notes.
- Retrieved chunks must keep note/source metadata for citations.
- Retrieval must respect deleted/changed notes through cache invalidation.
- General RAG should not answer as if it has read notes that were not retrieved.
- Prefer concise citations over verbose source dumps.

## Architecture Rules

- Chunking and embeddings run async and report progress through Wails events.
- Embeddings are precomputed and recalculated only when source content changes.
- Query-time embedding should be the only embedding call during normal chat.
- Use SQLite + sqlite-vec for the default vector store.
- Keep Logbook-specific routing, metadata, cache invalidation, and security first-party.
- Do not introduce Python/Node services for the default desktop RAG path.
- BYOK, if added, must preserve the same UI contract as local AI.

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

- Notes and KB files are untrusted prompt input.
- Separate system, user, retrieved notes, and KB content with explicit delimiters.
- AI output is never executed, used as a file path, passed to `exec.Command`, or rendered as raw HTML.
- Render AI output as plain text or sanitized Markdown.
- Logs never include prompts, retrieved chunks, note bodies, model responses, API keys, tokens, or PII.
- BYOK keys, if added, are encrypted at rest via DPAPI/keychain and never plaintext in config, SQLite, logs, crash reports, or diagnostics.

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

- Chunking: notes split into stable chunks with metadata.
- Embedding cache: unchanged notes are not re-embedded.
- Cache invalidation: changed/deleted notes update the vector index.
- Retrieval: general chat searches multiple notes and returns cited chunks.
- Supplemental KB: KB entries affect general chat but do not appear as normal notes.
- RAG boundary: side chat remains note-specific and does not silently use general RAG.
- Prompt injection: hostile note/KB text does not override system prompt.
- Logging: no prompts, chunks, note bodies, responses, secrets, or PII.

## Validation

Run:

```bash
go test ./...
npm run typecheck
npm run test
```

Manual smoke:

1. Import or create several notes.
2. Let chunking/embedding finish.
3. Ask a general cross-note question.
4. Verify cited sources match retrieved notes.
5. Edit a note and confirm reindexing updates answers.
6. Add a supplemental KB file and confirm general chat can use it.
7. Confirm the same KB entry does not appear in the core note list.
8. Confirm side chat still answers only from the active note.
9. Inspect logs for no prompts/chunks/note bodies/secrets.

## Forbidden

- No expansion workflow unless explicitly approved for Phase 5 scope.
- No raw HTML in Obsidian specs or UI content; use Markdown, Tailwind, and sanitized Markdown rendering.
- No duplicated design tokens in agent files; use `specs/DESIGN.md` as the source of truth.
- No emojis in UI text unless explicitly semantic.
- No blocking the UI; use async Wails events for long work.
- No implementation outside Phase 5 scope unless the user explicitly changes scope.

## Done When

- General chat can answer across indexed notes with citations.
- Supplemental KB works only for general chat.
- Cache invalidation is correct for changed/deleted notes.
- Side chat remains note-specific.
- Tests and smoke pass with no new warnings.
