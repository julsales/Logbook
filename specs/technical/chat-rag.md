# Technical Contract — Chat and RAG

## Context boundaries

- Note side chat is scoped to the active note/selection and must not silently invoke cross-note retrieval.
- General chat is the cross-note retrieval surface and may include approved supplemental knowledge-base documents.
- Ask/Explain/Socratic alter response style, not storage/context boundaries.
- Chat-triggered flashcard creation uses preview/confirmation before persistence.
- Chat-triggered generated quizzes use the same preview boundary and create an attempt only after explicit user start.
- Study-tool protocol adapters do not change context scope: side-chat candidates use only the active note/selection and never silently invoke general RAG.

## Retrieval

- Notes and approved supplemental source documents are chunked and embedded before retrieval.
- Embeddings are cached with source/model identity and invalidated when the source changes/is removed.
- Note indexing is automatic and incremental ([0035](../../docs/decisions/0035-notes-are-indexed-incrementally-in-the-background.md)): `notes.Service` signals every content change, and `rag.AutoSync` runs a debounced background `SyncNotes` pass. A pass re-chunks notes whose `content_hash` differs from the `source_hash` stored on their chunks, drops chunks of deleted notes, and embeds every chunk lacking a vector for the current embedding model, so a model change is also caught up.
- `AutoSync` runs one pass when a workspace opens, retries failed passes with backoff (the embedding model may be down), and emits `rag:sync` (`Status` idle/running/error, `Done`, `Total`) without any note content.
- General-chat retrieval first flushes pending indexing for up to 15 seconds (`rag.FreshRetriever`), so a note saved moments ago is found; if the pass fails or times out it retrieves from what is already indexed.
- `GetRAGStatus` and `ReindexKnowledge` back the status line and the Reindex button in general chat. Reindex drops note chunks and embeddings and rebuilds them; source documents are not touched.
- Query-time retrieval embeds the query, scores stored vectors in Go, returns bounded top hits, and keeps source metadata for citations.
- General-chat answers persist citations to the retrieved sources used for the turn, one per retrieved chunk.
- A general-chat request is: a system message (note guard, mode style and conversation rules, the chat pre-prompt under "The user's chat preferences:", the conversation summary if any, output-language directive last), then the newest earlier messages of the current thread after its summary (the current thread: highest `general_chat_threads.opened_order`, then newest id; `OpenGeneralChat` raises a thread's order, refused while a reply generates; at an 8k window at most 20 messages and 8,000 characters, scaled up to 60 and 40,000 in larger windows; each cut to 1,200) as user/assistant turns, then one user message with the delimited retrieved notes and, last, the user's latest message. Retrieval uses the latest message, plus the previous user message when the latest is under 40 characters. Earlier turns, the pre-prompt and the summary get the same delimiter and chat-template escaping as notes.
- Compaction ([0038](../../docs/decisions/0038-long-general-chats-are-compacted-into-a-rolling-summary.md)): when the messages after the summary pass the history limits, the older ones are folded into `general_chat_threads.summary` by one non-streamed call with the previous summary, before the reply; `summary_through_message_id` marks the last folded message. The newest messages stay verbatim (8 at 8k, two fifths of the message limit above), cut to whole exchanges within half the character budget, so compaction does not fire every turn. Only chat messages count: retrieved notes are per message, capped at `notesBudgetRunes` (lowest-ranked chunks dropped, the last one cut) and never stored as history. A failed call keeps the old summary and trims history to the budget. Messages are never deleted.
- A note-chat request ([0040](../../docs/decisions/0040-the-note-chat-remembers-the-conversation-like-the-general-chat.md)) has the same shape: a system message (mode style and note-chat conversation rules, the pre-prompt as preferences, the note's summary if any, output language last), the earlier messages of that note's thread after its summary as turns, then one user message with the delimited note or selection and, last, the latest message (or the steer instruction). History limits, their scaling and compaction are shared with general chat (`internal/chatmemory`), with the summary in `chat_threads` (migration 010). The note is rebuilt for each message, never stored as history and never counted toward compaction; another note's thread is never read.
- Supplemental KB documents do not automatically become editable notes.

Historical implementation details such as earlier default retrieval limits/tests are available in `../history/phase-5/` when debugging, but current code/tests and this contract own current behavior.
