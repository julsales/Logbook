# 0006. Agent-generated study artifacts

- Status: Accepted
- Date: 2026-09-17

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Local chat models may propose flashcards or quiz questions through a typed, allowlisted study-tool contract. Tool calls and schema-constrained JSON are protocol adapters. Quiz and flashcard payloads keep separate shapes and validators.
- Generated flashcards and quizzes always stop at a typed preview. Flashcards are persisted and quiz attempts are started only after an explicit user confirmation; consuming a proposal twice must not duplicate durable study data. Dismissing a typed preview deletes that pending proposal. A missing proposal is not reported as already consumed. Eval rankings recommend a measured model/transport pair and do not replace the user's selected chat model.
- The production protocol default is selected from reproducible local-model evaluations of correctness, safety, and latency. A protocol fallback, if retained, is bounded to one explicit retry and never loops or persists partial output.
- Evaluations cover the compatible chat models already installed on the machine, skip embedding-only models explicitly, do not download weights, and never store note bodies, prompts, or raw model responses in reports.
- Evaluation reports distinguish the global protocol recommendation across evaluated models from the best individual model/protocol pair. Installed models outside the catalog hardware budget are reported as hardware-incompatible and receive no evaluation requests (2026-10-20).
