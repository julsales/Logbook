# 0007. Engineering workflow and maintainability

- Status: Accepted
- Date: 2026-09-19

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Non-trivial behavior changes and testable bug fixes follow strict **RED-GREEN-REFACTOR**. Testable bug fixes include a regression test that fails before the fix and passes after it.
- Production code is organized into focused, cohesive modules/packages by stable domain and responsibility. Avoid god objects, catch-all managers, cyclic dependencies, cross-layer shortcuts, and phase-shaped production code.
- Keep cyclomatic complexity low by refactoring excessive branching and nesting into clearer responsibilities, guard clauses, focused helpers, table-driven dispatch, domain types, or explicit state machines as appropriate.
- There is no arbitrary numeric cyclomatic-complexity limit unless repository tooling later adopts and enforces one; readability and safe testability are the governing constraints.
- Prefer simple, explicit, testable code and narrow boundaries over clever abstractions, speculative interfaces, hidden indirection, or framework-style magic.
