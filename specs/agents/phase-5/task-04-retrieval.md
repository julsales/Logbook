# Phase 5 Task 04 — Cross-note retrieval

## Goal

Retrieve cited chunks across notes for a query. General RAG must not answer as if it has read notes that were not retrieved. Side chat must not use this retriever.

## API

```go
type Hit struct {
    ChunkID    int64
    SourceKind string // note | kb
    SourceID   int64
    Title      string
    Text       string
    Score      float64
}

func (s *Service) Retrieve(ctx context.Context, query string, limit int) ([]Hit, error)
```

- Embed the query with the same Embedder/model as chunk vectors (query-time embedding).
- Score with cosine similarity over stored BLOBs in Go (works with modernc / `CGO_ENABLED=0`).
- Return top `limit` hits (default 8, max 20). Skip empty query.
- Each hit keeps source metadata for citations (`Title` from the note title or KB title).
- A planted token that exists only in an unindexed/unretrieved note must not appear in hits.
- Logs omit query text, chunk text, and vectors.

## Tests first

1. Two notes with distinct unique tokens: a query matching note A returns A's chunk and not B's unique token.
2. Limit is respected.
3. Empty query returns no hits and does not call Embedder.
4. Logs omit query and chunk text.

No UI. Do not wire into `chat.Service.Send` (side chat) in this task.
