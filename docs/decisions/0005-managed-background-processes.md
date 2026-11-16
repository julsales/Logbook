# 0005. Managed background processes

- Status: Accepted
- Date: 2026-09-15

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- On Windows, Logbook-managed Ollama and hardware-probe subprocesses run without opening visible console windows.
