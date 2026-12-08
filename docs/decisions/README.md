# Decisions

Architecture Decision Records (ADRs) for Logbook: one file per durable decision, numbered in order. The format is in [`template.md`](template.md) and the rules are in [0027](0027-record-decisions-as-adrs.md).

- A new decision is a new file. An accepted decision is never rewritten; a later ADR supersedes it.
- There is no hand-written list of the decisions ([0055](0055-the-decision-index-is-generated-from-the-adr-files.md)): the files are the index.
  - `go run ./cmd/adr list` prints the decisions in force; `--all` includes the superseded ones.
  - `go run ./cmd/adr new "Title"` creates the next ADR; `go run ./cmd/adr renumber FILE` fixes a number taken twice.
- `go test ./tests/docs/` checks the fields, that each number is used once, and the links. Gaps in the numbering are fine.

ML training decisions are in [Logbook-ML `docs/decisions/`](https://github.com/Logbook-Team/Logbook-ML/tree/main/docs/decisions).
