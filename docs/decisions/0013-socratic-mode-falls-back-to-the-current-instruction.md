# 0013. Socratic mode falls back to the current instruction

- Status: Superseded by [0025](0025-ml-features-are-downloadable-predictive-models.md)
- Date: 2026-10-20

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- When the fine-tuned Socratic model is missing, Socratic mode uses the selected chat model with the current Socratic instruction.
