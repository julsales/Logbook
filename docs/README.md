# Documentation

Logbook keeps documentation structured for both humans and coding agents: a small set of routers points to focused current contracts, while historical implementation detail remains available without being loaded by default.

## Start here

| Document | Purpose |
| --- | --- |
| [`../README.md`](../README.md) | Current capabilities plus setup, test, build, packaging, and release commands. |
| [`../AGENTS.md`](../AGENTS.md) | Repository-wide agent/engineering rules and context-loading policy. |
| [`../CONTEXT.md`](../CONTEXT.md) | Living human-confirmed project decisions and shared terminology. |
| [`../specs/README.md`](../specs/README.md) | Router to focused current product/business/technical specs. |
| [`../DESIGN.md`](../DESIGN.md) | Design tokens and visual-system rules. |

## Academic proposal

[`ml/docs/Logbook_Revisao_SR1.pdf`](../ml/docs/Logbook_Revisao_SR1.pdf) is the SR1-revised project proposal (CESAR School, Grupo 5). Its Machine Learning scope is summarized as a current contract in [`../specs/features/ml-track.md`](../specs/features/ml-track.md). Everything else about the ML track (training, evals, dashboard, data and its docs) lives in [`ml/`](../ml/README.md); [`ml/docs/README.md`](../ml/docs/README.md) explains how to run each ML step.

## Current specs vs history

Current contracts are intentionally split by topic under `specs/features/`, `specs/business-rules/`, and `specs/technical/`. Agents should load only the files selected by `specs/README.md` for the task at hand.

The `consolidated.md` files remain as lightweight compatibility indexes so old links do not become dead ends; they are not giant documents agents must preload.

Dated files under `specs/**/changelog/` preserve decision/rationale history. Completed phase/task instructions live under `specs/history/` and are useful when debugging regressions or reconstructing original intent, but they are **not current sources of truth**.

## User decisions

`CONTEXT.md` is the durable bridge between user conversations and repository documentation. When the user/maintainer makes a lasting product, UX, architecture, scope, workflow, or terminology decision, agents must update `CONTEXT.md` and the relevant focused spec in the same change. Replaced decisions should be marked superseded instead of silently disappearing.

## Contributor and agent workflows

`docs/agents/` is also the repository configuration surface for the Matt Pocock engineering skills:

- [`agents/issue-tracker.md`](agents/issue-tracker.md) — Linear issue/PRD teams and `/wayfinder` conventions.
- [`agents/triage-labels.md`](agents/triage-labels.md) — canonical issue/PR triage labels.
- [`agents/domain.md`](agents/domain.md) — domain/context loading and decision-capture guidance.

## Documentation policy

- Do not create another root roadmap or active phase plan; planned work belongs in Linear and its synced GitHub issues/PRs.
- Do not maintain a separate executable/static wireframe as a second UI source of truth.
- Do not copy the same contract into multiple large files; link to the focused owner instead.
- Preserve useful historical implementation context under `specs/history/` rather than treating it as active instructions.
- Keep `CONTEXT.md` concise and human-confirmed; it is not a scratchpad.
- When code, current specs, and context disagree, investigate and reconcile them in the same change.
