# 0040. The note chat remembers the conversation like the general chat

- Status: Accepted
- Date: 2026-12-02

## Context

The note side chat sent only the latest message with the note, so it forgot the user's name, instructions such as "answer in one sentence", and its own previous reply. The general chat already got conversation memory ([0037](0037-general-chat-is-a-conversation-with-a-new-chat-button.md)), compaction ([0038](0038-long-general-chats-are-compacted-into-a-rolling-summary.md)) and history that scales with the context window ([0039](0039-the-chat-context-window-fits-the-model-and-gpu.md)). Julia asked for the note chat to get the same memory (LOG-57).

## Decision

- Each note chat reply sees the earlier messages of that note's thread as user/assistant turns, with the latest message last, through the same Ollama `/api/chat` conversation request as the general chat. Only the note's own thread is used; another note's chat never reaches it.
- The system message holds the mode style and the conversation rules for a note chat, never user text. The chat pre-prompt goes in the preferences below them; the summary, if any, follows.
- The note or the selection is rebuilt for each message and sent on the document channel; it is never stored as history and never counts toward compaction.
- History limits, the rolling summary (stored per note in `chat_threads.summary` and `summary_through_message_id`) and their scaling with the context window are the general chat's, from one shared implementation.
- The note chat has no New chat: one thread per note, as before.

## Consequences

- A note chat keeps the user's name and instructions across a long session, at the cost of a summary call every few exchanges once it passes the limits.
- Both chats change together: a change to the limits or the summary prompt applies to both.
