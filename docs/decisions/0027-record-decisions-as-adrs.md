# 0027. Record decisions as ADRs

- Status: Accepted
- Date: 2026-11-16

## Context

`CONTEXT.md` grew into a long mix of current rules and history, and stale entries stayed next to the decisions that replaced them. Julia approved ADRs with a template, a rule in `AGENTS.md` and a CI check (2026-11-16).

## Decision

- Every durable decision is an Architecture Decision Record in `docs/decisions/`, in the MADR-style format of [`template.md`](template.md): a numbered file `NNNN-short-title.md` with Status, Date, Context and Decision.
- A new decision is a new ADR. A decision that changes is never edited in place: the new ADR supersedes it, and the old one gets `Status: Superseded by [NNNN](...)`.
- `CONTEXT.md` is a short index of the decisions in force plus the shared terminology. History never goes there.
- `tests/docs/decisions_test.go` runs in CI and fails when an ADR misses a required field, the numbering has a gap or a duplicate, a superseding link is broken, or `CONTEXT.md` grows past its size limit.

## Consequences

- Decisions are reviewed like code, one file per decision.
- Superseded decisions stay readable next to the ADR that replaced them.
