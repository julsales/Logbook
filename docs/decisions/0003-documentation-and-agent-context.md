# 0003. Documentation and agent context

- Status: Accepted
- Date: 2026-09-15

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- The root `PLAN.md` is retired as an active source of truth. Its Phase 1 hardening snapshot is preserved under `specs/history/phase-1/hardening-plan.md` for regression/debugging context.
- The standalone `wireframe/` implementation is retired. The production React UI is the screen-structure source of truth; `DESIGN.md` owns design tokens/system rules.
- Completed phase/task specs remain available under `specs/history/` because they contain useful original intent, boundaries, tests, and bug-regression context. They are historical reference only, not current requirements.
- Current specs are split into focused domain files and routed through `specs/README.md` so agents load only the context needed for a task.
- Dated changelogs remain part of the repository as decision/rationale history.
- The Matt Pocock engineering-skill setup remains supported through `docs/agents/issue-tracker.md`, `docs/agents/triage-labels.md`, and `docs/agents/domain.md`.
- ~~Agents must keep durable user decisions alive by updating `CONTEXT.md` and the affected focused spec in the same change.~~ Superseded 2026-11-16 by [0027](0027-record-decisions-as-adrs.md): a durable decision is a new ADR plus the affected focused spec.
