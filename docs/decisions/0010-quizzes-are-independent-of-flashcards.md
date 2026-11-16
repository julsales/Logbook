# 0010. Quizzes are independent of flashcards

- Status: Accepted
- Date: 2026-10-08

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- A quiz is generated from the reconciled note body or the current selection. It does not read or replay flashcards.
- `propose_quiz` is its own typed tool. A quiz payload rejects flashcard fields, and a flashcard payload rejects quiz fields.
- The note panel starts an offline quiz from the reconciled vault file by blanking one word. Chat quiz start uses the current selection when one is present, and otherwise that same reconciled note. The accepted answer is not readable from the prompt, fenced code is skipped, and this fallback is not the source of truth for model-generated quizzes. Model quizzes are confirmed `propose_quiz` proposals.
