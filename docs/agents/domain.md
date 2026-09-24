# Domain Docs

Use this workflow when a task introduces or changes project vocabulary, domain boundaries, product behavior, or architectural decisions.

## Before exploring

1. Read root `AGENTS.md`.
2. Read root `CONTEXT.md`.
3. Read `specs/README.md` and load only the focused specs relevant to the task.
4. Read relevant ADRs under `docs/adr/` when present.
5. Consult `specs/history/` only when a regression or old implementation decision makes historical context useful.

Do not load a whole historical phase by default.

## Capture user decisions

When the user/maintainer confirms a durable decision that affects product behavior, UX, architecture, scope, workflow, or terminology:

- update `CONTEXT.md` with the concise current decision;
- update the affected focused spec in the same change;
- add/update a dated changelog when the reasoning should be preserved;
- if replacing an older decision, mark the old one superseded instead of silently deleting it.

Do not promote guesses, brainstorming, or agent preferences into `CONTEXT.md`. A decision must be human-confirmed or already established by an authoritative current contract.

## Vocabulary

Use terminology from `CONTEXT.md` consistently in issues, proposals, hypotheses, code, tests, and documentation. If a new term becomes durable and shared, add it there.

## ADR conflicts

If proposed work contradicts an existing ADR, surface the conflict explicitly. An explicit newer user decision may supersede an ADR, but the ADR/context/spec must be reconciled rather than silently ignored.
