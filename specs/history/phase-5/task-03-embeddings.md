# Phase 5 Task 03 — Embeddings and cache invalidation

## Goal

Embed `rag_chunks` with the allowlisted embed model (`nomic-embed-text`). Skip unchanged source hashes. Invalidate on edit/delete. Query-time embedding is later (Task 04); this task precomputes chunk vectors.

## API

Inject an `Embedder`:

```go
type Embedder interface {
    Embed(ctx context.Context, modelID string, texts []string) ([][]float32, error)
}
```

Production adapter may call Ollama `/api/embed` (or `/v1/embeddings`) later; this task can ship the interface + SQLite persistence.

```go
func (s *Service) EmbedNote(ctx context.Context, noteID int64) error
func (s *Service) RemoveNote(noteID int64) error
```

- `ValidateModelID` for `ai.EmbedModel`.
- Store little-endian float32 blobs in `rag_embeddings.vector` with `dims` and `model_id`.
- If chunk `source_hash` and embedding row already exist for the same model, do not call Embedder for that chunk.
- Edit (new hash) → re-chunk (Task 02, atomic) then re-embed changed chunks; delete stale embedding rows. A failed re-chunk rolls back so previous chunks and embeddings remain.
- Delete note → `rag_chunks` / embeddings for `source_kind=note` + that id are gone (FK cascade from chunks is OK if you delete chunks).
- Logs omit vectors, texts, and note bodies. Model id is OK.

## Tests first

1. First `EmbedNote` calls Embedder once per new chunk and persists blobs with the correct dims.
2. Second `EmbedNote` with unchanged hash does not call Embedder.
3. After body/hash change, Embedder is called again and old vectors are not left attached to stale chunk text.
4. `RemoveNote` leaves zero chunks/embeddings for that note.
5. Logs omit texts and vectors.
6. If a re-index insert fails, previous chunks and embeddings remain.

No UI. No chat Send.
