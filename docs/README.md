# Documentation

Logbook keeps documentation structured for both humans and coding agents: a small set of routers points to focused current contracts, while historical implementation detail remains available without being loaded by default.

## Start here

| Document | Purpose |
| --- | --- |
| [`../README.md`](../README.md) | Current capabilities plus setup, test, build, packaging, and release commands. |
| [`../AGENTS.md`](../AGENTS.md) | Repository-wide agent/engineering rules and context-loading policy. |
| [`../CONTEXT.md`](../CONTEXT.md) | Short index of the decisions in force and shared terminology. |
| [`decisions/`](decisions/README.md) | One ADR per durable decision, including superseded ones. |
| [`../specs/README.md`](../specs/README.md) | Router to focused current product/business/technical specs. |
| [`../DESIGN.md`](../DESIGN.md) | Design tokens and visual-system rules. |
| [`ml.md`](ml.md) | ML track: what lives here and what lives in Logbook-ML, with examples; how a trained model reaches the app; where each evaluation runs. |

## Academic proposal

The ML track's proposal (SR1 revision, CESAR School, Grupo 5), its contract (`docs/specs/ml-track.md`), the course requirements, the model training and its data live in [Logbook-Team/Logbook-ML](https://github.com/Logbook-Team/Logbook-ML). This repository keeps the app side of the downloadable models and the offline commands that need the app's code; [`ml.md`](ml.md) is the single page on what goes where.

## Current specs vs history

Current contracts are intentionally split by topic under `specs/features/`, `specs/business-rules/`, and `specs/technical/`. Agents should load only the files selected by `specs/README.md` for the task at hand.

The `consolidated.md` files remain as lightweight compatibility indexes so old links do not become dead ends; they are not giant documents agents must preload.

Dated files under `specs/**/changelog/` preserve decision/rationale history. Completed phase/task instructions live under `specs/history/` and are useful when debugging regressions or reconstructing original intent, but they are **not current sources of truth**.

## User decisions

Each durable decision from the user/maintainer is an ADR in [`decisions/`](decisions/README.md), and `CONTEXT.md` lists the ones in force. A new decision is a new ADR; a changed decision supersedes the old ADR instead of editing it. The rules are in `AGENTS.md`.

## Kinds of documentation

Each document has one job, following the [Diátaxis](https://diataxis.fr/) split:

| Kind | Where |
| --- | --- |
| Getting started (tutorial) | [`../README.md`](../README.md): setup, run, test, build |
| How-to guides | [`rag/README.md`](rag/README.md) (RAG evaluation), [`agents/`](agents/) (issue tracker, triage, domain workflow) |
| Reference | [`../specs/`](../specs/README.md) (current contracts), [`../DESIGN.md`](../DESIGN.md) (design tokens) |
| Explanation | [`ml.md`](ml.md) (the ML repository split), [`decisions/`](decisions/README.md) (why each decision was made) |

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
