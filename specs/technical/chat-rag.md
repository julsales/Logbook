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
- Query-time retrieval embeds the query, scores stored vectors in Go, returns bounded top hits, and keeps source metadata for citations.
- General-chat answers persist citations to the retrieved sources used for the turn.
- Supplemental KB documents do not automatically become editable notes.

Historical implementation details such as earlier default retrieval limits/tests are available in `../history/phase-5/` when debugging, but current code/tests and this contract own current behavior.
