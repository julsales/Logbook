# 0035. Notes are indexed incrementally in the background

- Status: Superseded by [0053](0053-the-note-index-keeps-itself-current.md)
- Date: 2026-11-25

## Context

General chat only found material that had been indexed by `cmd/logbook-ml rag-index` or imported as a source document. Notes created, edited, imported or deleted in the app were never chunked or embedded, so asking the chat about something written after the last manual index returned nothing, and deleted notes could keep stale chunks. The Socratic model will also search notes and documents through this retrieval. Julia asked on 2026-11-25 for notes to be reindexed when they change, in the background, with a way to reindex on demand.

## Decision

- Creating, editing (in the app or on disk), importing and deleting a note updates its retrieval index automatically, in the background, without blocking the UI.
- Indexing is incremental: only notes whose content hash changed, notes that were never indexed and chunks without a vector for the current embedding model are processed; chunks of deleted notes are removed.
- Opening a workspace runs a catch-up pass for anything that changed while the app was closed or the embedding model was unavailable.
- The user can rebuild the note index on demand from general chat, and sees a short status line.

## Consequences

- Retrieval depends on the local embedding model being available. When it is not, notes stay chunked and are embedded on a later pass; chat retrieves from what is already indexed.
- Source documents (KB) keep their own import-time indexing; they only share the "missing embeddings" catch-up.
- UI beyond the status line and the button is left to the planned UI overhaul.
