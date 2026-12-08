# 0053. The note index keeps itself current

- Status: Accepted
- Date: 2026-12-06

## Context

[0035](0035-notes-are-indexed-incrementally-in-the-background.md) made note indexing incremental and automatic, but left two gaps. Notes that were chunked while the embedding model was missing waited for the next retry (up to five minutes) after the model finished downloading, and a pass that failed before the local AI engine was ready had the same wait. The Reindex button also read as a routine step, although nothing in normal use needs it. Issue #206 asked that reindexing not be manual.

## Decision

- The note index is brought up to date by the app, only where needed, and never blocks the UI. Passes are incremental: they compare each note's content hash with the stored one, drop chunks of deleted notes, and embed only chunks lacking a vector for the current index key (`rag.IndexModelKey`).
- A pass runs after a debounce on create, edit, delete, import and external file changes picked up by reconciliation; when a workspace opens (startup and workspace switch), comparing the index with the notes; and a full pass without waiting for a debounce or retry as soon as the embedding model finishes downloading or the local AI engine becomes ready.
- A new index key or prefix version needs no user step: vectors under an older key count as missing and are re-embedded by the next pass.
- Progress arrives as `rag:sync` events and is shown as a small status line with a progress bar in general chat.
- The manual action stays only as a fallback, named "Rebuild index": it drops note chunks and vectors and rebuilds them, for a damaged index. Source documents are never touched.

## Consequences

- Retrieval still depends on the local embedding model; while it is missing, notes stay chunked and the status line says indexing is waiting for it.
- Supplemental source documents keep their import-time indexing; only vectors for chunks that already exist are caught up here.
- Supersedes 0035 as the decision in force; its incremental design is unchanged.
