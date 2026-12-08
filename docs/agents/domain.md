# Domain Docs

Use this workflow when a task introduces or changes project vocabulary, domain boundaries, product behavior, or architectural decisions.

## Before exploring

1. Read root `AGENTS.md`.
2. Read root `CONTEXT.md` (how to record decisions, and the terminology), and run `go run ./cmd/adr list` for the decisions in force.
3. Read `specs/README.md` and load only the focused specs relevant to the task.
4. Read the relevant ADRs under `docs/decisions/`.
5. Consult `specs/history/` only when a regression or old implementation decision makes historical context useful.

Do not load a whole historical phase by default.

## Capture user decisions

When the user/maintainer confirms a durable decision that affects product behavior, UX, architecture, scope, workflow, or terminology:

- write a new ADR in `docs/decisions/` from `docs/decisions/template.md`, with `go run ./cmd/adr new "Title"` (next free number); there is no index to update;
- update the affected focused spec in the same change;
- if replacing an older decision, mark the old ADR `Superseded by` the new one; never rewrite an accepted ADR.

Do not promote guesses, brainstorming, or agent preferences into an ADR or `CONTEXT.md`. A decision must be human-confirmed or already established by an authoritative current contract.

## Vocabulary

Use terminology from `CONTEXT.md` consistently in issues, proposals, hypotheses, code, tests, and documentation. If a new term becomes durable and shared, add it there.

## ADR conflicts

If proposed work contradicts an existing ADR, surface the conflict explicitly. An explicit newer user decision may supersede an ADR, but it is recorded as a new ADR that supersedes the old one, with the spec reconciled, rather than silently ignored.
