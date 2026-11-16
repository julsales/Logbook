# 0019. Chat steer mode

- Status: Accepted
- Date: 2026-10-25

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Sending while a side-chat or general-chat reply is generating interrupts that completion instead of queueing behind it (issue #92 / LOG-6). This replaces the earlier general-chat behavior that blocked a second send until the active reply finished.
- The partial reply stays in the transcript, marked `_(interrupted)_`. The follow-up request carries the earlier request and the new message as instructions. The partial reply is model output, so it is sent inside the delimited reference material, never as an instruction.
