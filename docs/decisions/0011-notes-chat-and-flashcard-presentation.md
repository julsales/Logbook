# 0011. Notes, chat, and flashcard presentation

- Status: Accepted
- Date: 2026-10-08

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Selecting or creating a note closes the notes list so the editor reclaims that space.
- General chat and note chat keep the newest streamed content in view.
- General chat uses the wider conversation column, and assistant Markdown uses the same body size as user messages.
- Compact delete controls for notes and flashcards are icon buttons with accessible names. Confirmation dialogs stay text buttons.
- Flashcard review history is a collapsed disclosure that shows the entry count.
