package rag

import (
	"database/sql"
	"fmt"
	"time"
)

type chunkDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
}

type repository struct {
	db chunkDatabase
}

func newRepository(db chunkDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) replaceNoteChunks(noteID int64, sourceHash string, chunks []string) error {
	if _, err := r.db.Exec(
		`DELETE FROM rag_chunks WHERE source_kind = ? AND source_id = ?`,
		SourceKindNote, noteID,
	); err != nil {
		return fmt.Errorf("delete rag chunks: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	for index, text := range chunks {
		if _, err := r.db.Exec(
			`INSERT INTO rag_chunks (source_kind, source_id, chunk_index, text, source_hash, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			SourceKindNote, noteID, index, text, sourceHash, now, now,
		); err != nil {
			return fmt.Errorf("insert rag chunk: %w", err)
		}
	}
	return nil
}
