# 0055. The decision index is generated from the ADR files

- Status: Accepted
- Date: 2026-12-06

## Context

[0027](0027-record-decisions-as-adrs.md) and [0046](0046-context-lists-decisions-by-title.md) kept a hand-written list of the decisions in `CONTEXT.md` and a table in `docs/decisions/README.md`, and `tests/docs` required the numbers to run from 0001 without gaps. With several PRs open at once, every one of them failed the check or conflicted with the others: a PR numbered 0054 failed until the PRs holding 0043 to 0053 merged, two PRs could take the same number, and every PR edited the same index lines. Julia asked to stop hand-maintaining the index (2026-12-06).

## Decision

- The ADR files in `docs/decisions/` are the only index. `CONTEXT.md` and `docs/decisions/README.md` carry no list of decisions.
- `go run ./cmd/adr list` prints the decisions in force by number and title (`--all` adds superseded ones, with status and date).
- `go run ./cmd/adr new "Title"` creates the next ADR from the template, using a number that is free in the working tree and in every remote branch.
- `go run ./cmd/adr renumber FILE [number]` renames an ADR, fixes its heading and rewrites the links to it, for when two parallel PRs took the same number.
- `tests/docs` checks that each ADR is named `NNNN-short-title.md`, has Status, Date, Context and Decision, has a number no other ADR uses, and that its links resolve. Gaps in the numbering are allowed. There is no index check and no size limit on `CONTEXT.md`.
- This replaces [0046](0046-context-lists-decisions-by-title.md) and amends the index rules of [0027](0027-record-decisions-as-adrs.md).

## Consequences

- A PR that records a decision adds one file, plus the status line of any ADR it supersedes. It no longer touches `CONTEXT.md` or the README.
- Two PRs that take the same number do not conflict in git; `tests/docs` fails on the PR that merges second, and `adr renumber` fixes it in one command.
- An ADR title must say what was decided, since the list is built from titles.
- The decisions are no longer visible by opening `CONTEXT.md`; agents run `adr list` or read the file names in `docs/decisions/`.
