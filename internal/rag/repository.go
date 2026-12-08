package rag

import (
	"database/sql"
	"fmt"
	"time"

	"logbook/internal/embedding"
)

type repository struct {
	db *sql.DB
}

type storedChunk struct {
	ID         int64
	SourceKind string
	SourceID   int64
	Index      int
	Text       string
	SourceHash string
}

func newRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func (r *repository) replaceNoteChunks(noteID int64, sourceHash string, chunks []string) error {
	return r.replaceSourceChunks(SourceKindNote, noteID, sourceHash, chunks)
}

func (r *repository) replaceSourceChunks(sourceKind string, sourceID int64, sourceHash string, chunks []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin rag chunk replace: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := replaceSourceChunksTx(tx, sourceKind, sourceID, sourceHash, chunks); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rag chunk replace: %w", err)
	}
	return nil
}

func replaceSourceChunksTx(tx *sql.Tx, sourceKind string, sourceID int64, sourceHash string, chunks []string) error {
	if _, err := tx.Exec(
		`DELETE FROM rag_chunks WHERE source_kind = ? AND source_id = ?`,
		sourceKind, sourceID,
	); err != nil {
		return fmt.Errorf("delete rag chunks: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	for index, text := range chunks {
		if _, err := tx.Exec(
			`INSERT INTO rag_chunks (source_kind, source_id, chunk_index, text, source_hash, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			sourceKind, sourceID, index, text, sourceHash, now, now,
		); err != nil {
			return fmt.Errorf("insert rag chunk: %w", err)
		}
	}
	return nil
}

func (r *repository) deleteSource(sourceKind string, sourceID int64) error {
	if _, err := r.db.Exec(
		`DELETE FROM rag_chunks WHERE source_kind = ? AND source_id = ?`,
		sourceKind, sourceID,
	); err != nil {
		return fmt.Errorf("delete rag source: %w", err)
	}
	return nil
}

func (r *repository) sourceChunksMissingEmbedding(sourceKind string, sourceID int64, modelID string) ([]storedChunk, error) {
	rows, err := r.db.Query(
		`SELECT c.id, c.source_kind, c.source_id, c.chunk_index, c.text, c.source_hash
		 FROM rag_chunks c
		 LEFT JOIN rag_embeddings e ON e.chunk_id = c.id AND e.model_id = ?
		 WHERE c.source_kind = ? AND c.source_id = ? AND e.chunk_id IS NULL
		 ORDER BY c.chunk_index ASC`,
		modelID, sourceKind, sourceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list chunks missing embeddings: %w", err)
	}
	defer rows.Close()

	var chunks []storedChunk
	for rows.Next() {
		var chunk storedChunk
		if err := rows.Scan(&chunk.ID, &chunk.SourceKind, &chunk.SourceID, &chunk.Index, &chunk.Text, &chunk.SourceHash); err != nil {
			return nil, fmt.Errorf("scan chunk missing embedding: %w", err)
		}
		chunks = append(chunks, chunk)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chunks missing embeddings: %w", err)
	}
	return chunks, nil
}

func (r *repository) upsertEmbedding(chunkID int64, modelID string, vector []float32) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	blob := embedding.Encode(vector)
	if _, err := r.db.Exec(
		`INSERT INTO rag_embeddings (chunk_id, model_id, vector, dims, updated_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(chunk_id) DO UPDATE SET
		   model_id = excluded.model_id,
		   vector = excluded.vector,
		   dims = excluded.dims,
		   updated_at = excluded.updated_at`,
		chunkID, modelID, blob, len(vector), now,
	); err != nil {
		return fmt.Errorf("upsert rag embedding: %w", err)
	}
	return nil
}

type embeddedChunk struct {
	ChunkID    int64
	SourceKind string
	SourceID   int64
	Index      int
	Text       string
	Vector     []float32
}

func (r *repository) listEmbeddedChunks(modelID string) ([]embeddedChunk, error) {
	rows, err := r.db.Query(
		`SELECT c.id, c.source_kind, c.source_id, c.chunk_index, c.text, e.vector
		 FROM rag_chunks c
		 JOIN rag_embeddings e ON e.chunk_id = c.id
		 LEFT JOIN notes n ON c.source_kind = 'note' AND n.id = c.source_id
		 WHERE e.model_id = ?
		   AND (c.source_kind <> 'note' OR (n.id IS NOT NULL AND n.trash_item_id IS NULL))`,
		modelID,
	)
	if err != nil {
		return nil, fmt.Errorf("list embedded chunks: %w", err)
	}
	defer rows.Close()

	var chunks []embeddedChunk
	for rows.Next() {
		var chunk embeddedChunk
		var blob []byte
		if err := rows.Scan(&chunk.ChunkID, &chunk.SourceKind, &chunk.SourceID, &chunk.Index, &chunk.Text, &blob); err != nil {
			return nil, fmt.Errorf("scan embedded chunk: %w", err)
		}
		chunk.Vector = embedding.Decode(blob)
		chunks = append(chunks, chunk)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate embedded chunks: %w", err)
	}
	return chunks, nil
}

func (r *repository) sourceTitle(sourceKind string, sourceID int64) string {
	var query string
	switch sourceKind {
	case SourceKindNote:
		query = `SELECT title FROM notes WHERE id = ?`
	case SourceKindKB:
		query = `SELECT title FROM ai_source_documents WHERE id = ?`
	default:
		return ""
	}
	var title string
	if err := r.db.QueryRow(query, sourceID).Scan(&title); err != nil {
		return ""
	}
	return title
}

type sourceRef struct {
	Kind string
	ID   int64
}

// sourceHashes maps each indexed source of a kind to the content hash its
// chunks were built from.
func (r *repository) sourceHashes(sourceKind string) (map[int64]string, error) {
	rows, err := r.db.Query(
		`SELECT source_id, MIN(source_hash) FROM rag_chunks WHERE source_kind = ? GROUP BY source_id`,
		sourceKind,
	)
	if err != nil {
		return nil, fmt.Errorf("list rag source hashes: %w", err)
	}
	defer rows.Close()

	hashes := map[int64]string{}
	for rows.Next() {
		var id int64
		var hash string
		if err := rows.Scan(&id, &hash); err != nil {
			return nil, fmt.Errorf("scan rag source hash: %w", err)
		}
		hashes[id] = hash
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rag source hashes: %w", err)
	}
	return hashes, nil
}

// sourcesMissingEmbedding lists sources with at least one chunk that has no
// vector for modelID.
func (r *repository) sourcesMissingEmbedding(modelID string) ([]sourceRef, error) {
	rows, err := r.db.Query(
		`SELECT DISTINCT c.source_kind, c.source_id
		 FROM rag_chunks c
		 LEFT JOIN rag_embeddings e ON e.chunk_id = c.id AND e.model_id = ?
		 WHERE e.chunk_id IS NULL
		 ORDER BY c.source_kind, c.source_id`,
		modelID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sources missing embeddings: %w", err)
	}
	defer rows.Close()

	var refs []sourceRef
	for rows.Next() {
		var ref sourceRef
		if err := rows.Scan(&ref.Kind, &ref.ID); err != nil {
			return nil, fmt.Errorf("scan source missing embeddings: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sources missing embeddings: %w", err)
	}
	return refs, nil
}

// countEmbeddedSources counts sources of a kind whose chunks all have a vector
// for modelID.
func (r *repository) countEmbeddedSources(sourceKind string, modelID string) (int, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM (
		   SELECT c.source_id
		   FROM rag_chunks c
		   LEFT JOIN rag_embeddings e ON e.chunk_id = c.id AND e.model_id = ?
		   WHERE c.source_kind = ?
		   GROUP BY c.source_id
		   HAVING SUM(CASE WHEN e.chunk_id IS NULL THEN 1 ELSE 0 END) = 0
		 )`,
		modelID, sourceKind,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count embedded sources: %w", err)
	}
	return count, nil
}

func (r *repository) deleteKind(sourceKind string) error {
	if _, err := r.db.Exec(`DELETE FROM rag_chunks WHERE source_kind = ?`, sourceKind); err != nil {
		return fmt.Errorf("delete rag kind: %w", err)
	}
	return nil
}
