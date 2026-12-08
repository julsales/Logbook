# Logbook — Project Context

The short index of the **durable user decisions** in force and the shared terminology. Each decision is an ADR in [`docs/decisions/`](docs/decisions/README.md); detailed behavior belongs in the focused specs linked from `specs/README.md`.

## How to record a decision

A durable user decision changes or constrains product behavior, UX, architecture, scope, repository workflow, or shared terminology.

1. Run `go run ./cmd/adr new "Title"` to create the next ADR from [`docs/decisions/template.md`](docs/decisions/template.md), then fill it in ([0027](docs/decisions/0027-record-decisions-as-adrs.md)). There is no index to update ([0055](docs/decisions/0055-the-decision-index-is-generated-from-the-adr-files.md)).
2. If it replaces a decision, mark the old ADR `Superseded by` the new one; it stays in `docs/decisions/`.
3. Reconcile the affected focused spec in the same change.

No history, debugging guesses or agent preferences here.

## Decisions in force

The ADR files are the only list. Run `go run ./cmd/adr list` for the durable user decisions in force (number and title), or `go run ./cmd/adr list --all` to include the superseded decisions. Open only the ADRs the task touches.

If two PRs took the same ADR number, `go run ./cmd/adr renumber <file>` fixes it.

## Shared terminology

Add only terms that must be used consistently across issues, specs, code and tests.

- **Side chat / note chat:** AI chat scoped to the active note/selection; it does not silently use cross-note retrieval.
- **General chat:** cross-note RAG chat over indexed notes and approved supplemental knowledge-base documents, with citations.
- **Historical task spec:** completed implementation instructions retained for debugging/rationale; not a current product contract.
- **Focused spec:** a current, topic-specific contract linked by `specs/README.md`.
- **ADR:** an Architecture Decision Record in `docs/decisions/`, one durable decision per file.
- **Base question / derived question:** an ENEM question used as generation input, and one of the multiple-choice items (A–E, one key) a local LLM generates from it.
- **`questao_valida`:** the binary human label for a derived question (consistent with the answer key, same content, standalone, single correct answer).
- **Study-tool candidate:** the typed, untrusted payload from a local-model protocol adapter. Flashcards and quizzes each have their own shape and validator.
