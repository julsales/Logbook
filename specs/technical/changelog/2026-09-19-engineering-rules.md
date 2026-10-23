# 2026-09-19 — Restore engineering workflow rules

The documentation cleanup merged in PR #94 successfully reduced stale planning/context surfaces, but it also made several durable engineering constraints too implicit.

The maintainer confirmed that these rules remain part of the project contract:

- non-trivial behavior changes and testable bug fixes use RED-GREEN-REFACTOR;
- testable bug fixes include regression coverage;
- production code stays organized into focused, cohesive modules/packages by stable domain and responsibility;
- god objects, catch-all managers, cyclic dependencies, and cross-layer shortcuts are avoided;
- cyclomatic complexity should remain low by refactoring excessive branching/nesting instead of growing large multi-responsibility functions;
- no arbitrary numeric complexity threshold is canonical unless repository tooling explicitly adopts one;
- simple, explicit, testable code is preferred over speculative abstractions and hidden indirection.

These constraints are now recorded in `AGENTS.md`, `CONTEXT.md`, and `specs/technical/architecture.md` so future documentation cleanup does not accidentally remove them again.
