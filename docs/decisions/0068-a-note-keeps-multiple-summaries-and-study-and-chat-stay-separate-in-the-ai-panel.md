# 0068. A note keeps multiple summaries, and Study and Chat stay separate in the AI panel

- Status: Accepted
- Date: 2026-12-10

## Context

Testing the AI panel on a note surfaced two colliding workflows and a limitation in summaries:
- `note_summaries` used `note_id` as its primary key, so a note could only save one summary, and saving a new one overwrote the previous one. Selection summaries could not be saved at all.
- The Chat tab duplicated the Study tab's action buttons (`Generate flashcards`, `Generate quiz`, `Summarize selection`, `Explain selection`) and broke the chat flow, while the chat message box stayed visible at the bottom of the Study tab so the two tabs' controls collided.

The maintainer decided to allow multiple saved summaries per note (including selection summaries) and to separate the Study and Chat tabs cleanly in the AI panel.

## Decision

- A note keeps multiple saved summaries (`note_summaries` keyed by `id`, with `scope` `'note'` or `'selection'`). Saving a whole-note summary or a selection summary adds a new entry without replacing earlier ones; each saved summary can be edited or deleted individually in the Summaries tab.
- Selection summaries in the Study tab can be edited and saved to the Summaries tab just like whole-note summaries.
- In the AI panel, Study and Chat are separate tabs without colliding controls: the Chat tab has only the note conversation and its composer (no study action buttons or chat-side proposals), and the Study tab has only the study actions and drafts (no chat message box at the bottom).

## Consequences

- Students can keep multiple summaries of a note and save summaries of specific passages side by side.
- The Chat tab stays focused on note conversation without competing action buttons, and the Study tab stays focused on generating and saving study artifacts.
