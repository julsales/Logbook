# Documentation

Logbook keeps active documentation intentionally small. Each document family has one responsibility so contributors and coding agents do not have to reconcile multiple competing roadmaps or implementation plans.

## Canonical documents

| Document | Purpose |
| --- | --- |
| [`../README.md`](../README.md) | Current product capabilities plus setup, test, build, packaging, and release commands. |
| [`../AGENTS.md`](../AGENTS.md) | Durable repository-wide engineering and safety constraints. |
| [`../DESIGN.md`](../DESIGN.md) | Design tokens and visual-system rules. |
| [`../specs/business-rules/consolidated.md`](../specs/business-rules/consolidated.md) | Durable product/data invariants and business rules. |
| [`../specs/features/consolidated.md`](../specs/features/consolidated.md) | Durable feature behavior and product scope. |
| [`../specs/technical/consolidated.md`](../specs/technical/consolidated.md) | Architecture, storage, security, and repository conventions. |

The dated changelog files under `specs/**/changelog/` are historical records. They can explain why a contract changed, but the corresponding `consolidated.md` is the current source of truth.

## Contributor and agent guides

`docs/agents/` contains workflow-specific guidance that is useful to contributors and coding agents but is not a product or architecture specification:

- [`agents/issue-tracker.md`](agents/issue-tracker.md) — how project work is represented in GitHub Issues.
- [`agents/triage-labels.md`](agents/triage-labels.md) — canonical issue/PR triage labels.
- [`agents/domain.md`](agents/domain.md) — how to approach domain terminology and architectural decisions.

## Documentation policy

- Do not add another standalone roadmap or phase plan. Track planned implementation work in GitHub Issues/PRs.
- Do not add an executable/static wireframe as a second UI source of truth. Update the real frontend and `DESIGN.md` together.
- Do not copy large sections between `README.md`, `AGENTS.md`, `docs/`, and `specs/`; link to the canonical document instead.
- `specs/` is for durable contracts, not task-by-task execution instructions.
- When code and docs disagree, verify tested production behavior and fix the relevant canonical document in the same change.
- Completed implementation plans remain available through Git history and merged PRs; they do not need to stay in the active tree.

## Where new documentation belongs

Use `README.md` for user/developer commands and current capabilities, `AGENTS.md` for durable engineering rules, `docs/` for workflows/how-tos, `specs/` for durable behavioral or architectural contracts, and `DESIGN.md` for visual-system rules.
