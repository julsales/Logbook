# 0008. Issue tracking

- Status: Accepted
- Date: 2026-09-26

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Linear is the canonical place to plan and manage Logbook issues and PRDs. GitHub Issues remains connected for repository and pull request context through the configured sync; do not maintain a separate GitHub Projects planning board or duplicate unsynced issues.
- `docs/agents/issue-tracker.md` defines the operational workflow and sync boundary.
