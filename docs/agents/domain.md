# Domain Docs

Use domain documentation when a task introduces or changes project vocabulary, boundaries, or architectural decisions.

## Before modeling a domain change

1. Read the root `AGENTS.md`.
2. Read the relevant durable contract under `specs/`:
   - `specs/business-rules/consolidated.md`
   - `specs/features/consolidated.md`
   - `specs/technical/consolidated.md`
3. Read `CONTEXT.md` or relevant ADRs under `docs/adr/` when those files exist.

Do not load old phase plans or implementation notes as requirements. Completed implementation history belongs in Git and merged PRs.

## Optional domain files

The repository may create these lazily when they become useful:

```text
/
├── AGENTS.md
├── CONTEXT.md          # optional shared glossary/context
├── docs/
│   ├── agents/
│   └── adr/            # optional architecture decisions
├── frontend/
├── internal/
└── specs/
```

If `CONTEXT.md` or `docs/adr/` does not exist, proceed using the durable consolidated specs rather than creating placeholder documentation.

## Vocabulary

When a shared glossary exists, use its terminology consistently in issues, proposals, code, tests, and documentation. If a concept is missing, decide whether it is truly a durable domain concept before adding it.

## ADR conflicts

If proposed work contradicts an existing ADR or consolidated technical contract, surface the conflict explicitly and update the decision record rather than silently overriding it.
