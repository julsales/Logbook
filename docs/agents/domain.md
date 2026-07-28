# Domain Docs

The Logbook repository uses a single-context domain documentation layout.

## Before exploring, read these

1. `AGENTS.md` at the repository root.
2. `specs/agents/index.md`.
3. The active phase file under `specs/agents/phase-*/AGENTS.md`.
4. `CONTEXT.md`, when present.
5. Relevant decisions under `docs/adr/`.

If the domain files do not exist, proceed silently. The domain-modeling workflow creates them lazily when terminology or architectural decisions are resolved.

## File structure

```text
/
├── AGENTS.md
├── CONTEXT.md
├── docs/
│   ├── agents/
│   └── adr/
├── frontend/
├── internal/
└── specs/
    └── agents/
```

## Use the glossary's vocabulary

When naming domain concepts in issues, proposals, hypotheses, code, or tests, use the terminology defined in `CONTEXT.md`.

If a required concept is absent, reconsider whether the terminology belongs to the project or record the gap for domain modeling.

## Flag ADR conflicts

If proposed work contradicts an existing ADR, surface the conflict explicitly instead of silently overriding the decision.
