# 0015. Chat generation controls

- Status: Accepted
- Date: 2026-10-25

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Both chats show generation immediately and offer Stop. Accidental duplicate submissions are blocked while a start/steer call is pending; intentional follow-up messages retain the steering behavior of #136.
- Stop targets the current job, including when its identifier arrives late. After Stop, the unsent question returns to the composer and the chat says the reply was stopped.
- Leaving a note or the general chat does not cancel generation; the reply keeps running in the background and is shown on return (maintainer decision, 2026-11-16).
- Generation events must be reconciled by the backend job identifier, including events arriving before the start response. An unknown or missing identifier cannot finish a pending UI run; late errors and cancellation failures must not replace feedback for a newer run.
