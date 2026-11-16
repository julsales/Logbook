# 0029. Repository layout

- Status: Accepted
- Date: 2026-11-16

## Context

Decided with the repository cleanup of 2026-11-16 (#164). Recorded in `CONTEXT.md` that day and moved to this ADR with the rest of the decisions ([0027](0027-record-decisions-as-adrs.md)).

## Decision

- Go `_test.go` files stay beside their package; frontend tests live in `frontend/src/tests/`, mirroring `components/` and `lib/`; `tests/integration/` holds integration/e2e coverage, `tests/ci/` the CI test scripts, and `tests/docs/` the documentation consistency checks.
- Local tool output such as `.impeccable/` is not versioned. `.claude/` and `.cursor/` stay versioned.
- Model evaluation reports stay versioned in `scripts/eval-study-tools/results/`, because they decide which AI models stay in the app.
- Commit messages and pull request titles follow [0028](0028-conventional-commits-in-english.md).
