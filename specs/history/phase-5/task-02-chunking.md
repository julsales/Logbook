# Phase 5 Task 02 — Stable note chunking

## Goal

Split note bodies into stable chunks with source metadata so later embedding/retrieval can cite notes. No embeddings, no LLM, no UI.

## Package

`internal/rag` (not `internal/phase5`). Depend on notes + workspace.

## Behavior

```go
func Chunk(text string) []string
func (s *Service) IndexNote(note notes.Note) error
```

- Split on Markdown headings and then on paragraphs; cap a chunk around ~800 runes; never drop leftover tail text.
- Persist rows in `rag_chunks` with `source_kind='note'`, `source_id=note.ID`, `chunk_index`, `text`, `source_hash=note.ContentHash`.
- Re-index of the same note replaces that note's chunks atomically (delete-then-insert in one transaction by source).
- Empty body → zero chunks (and any previous chunks for that note are removed).
- Logs omit chunk text and note bodies.

## Tests first

1. A heading + two paragraphs produce more than one chunk; order is stable across two `Chunk` calls.
2. `IndexNote` writes `rag_chunks` rows whose `source_id` matches the note and whose texts cover the unique tokens from that note only.
3. A second note's unique token never appears in the first note's stored chunks.
4. Re-index after an edited body updates chunks and `source_hash`.
5. Logs omit note bodies.
6. If a re-index insert fails, the previous chunks remain (atomic replace).

No UI. No embeddings yet (leave `rag_embeddings` empty).
