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
- A general-chat request is: a system message (note guard, mode style and conversation rules, the chat pre-prompt under "The user's chat preferences:", output-language directive last), then the newest earlier messages of the current thread (newest thread in `general_chat_threads`; at most 20 messages and 8,000 characters, each cut to 1,200) as user/assistant turns, then one user message with the delimited retrieved notes and, last, the user's latest message. Retrieval uses the latest message, plus the previous user message when the latest is under 40 characters. Earlier turns and the pre-prompt get the same delimiter and chat-template escaping as notes.
- Supplemental KB documents do not automatically become editable notes.

Historical implementation details such as earlier default retrieval limits/tests are available in `../history/phase-5/` when debugging, but current code/tests and this contract own current behavior.
