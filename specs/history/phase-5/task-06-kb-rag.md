# Phase 5 Task 06 — Supplemental KB in general RAG

## Goal

Settings-managed supplemental Markdown/TXT/PDF references (`ai_source_documents` from Phase 3) participate in general chat RAG and **must not** appear as normal notes.

## Behavior

- Index KB documents as `rag_chunks.source_kind='kb'` using extracted text (`sourcedocs.Text`).
- `Retrieve` may return `source_kind=kb` hits with the document title.
- `notes.List` / note list UI must not gain a row for a KB import.
- Side chat Completer document still never includes KB text unless that text was copied into the active note.
- Re-index / remove when the source document is deleted if a delete API exists; otherwise IndexKB(id) + RemoveKB(id) on the rag service is enough.

## Tests first

1. After indexing a KB doc with a unique token, Retrieve for that token returns a kb hit; `notes.List` count is unchanged.
2. General chat Send Completer document can contain the KB token.
3. Side chat Send Completer document does not contain the KB token.
4. Logs omit KB body text.

No full Settings UI required; thin `app.go` IndexSourceDocument / existing ImportSourceDocument hook is OK.
