package rag

import (
	"database/sql"
	"fmt"
	"time"
)

type repository struct {
	db *sql.DB
}

func newRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func (r *repository) replaceNoteChunks(noteID int64, sourceHash string, chunks []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin rag chunk replace: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := replaceNoteChunksTx(tx, noteID, sourceHash, chunks); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rag chunk replace: %w", err)
	}
	return nil
}

func replaceNoteChunksTx(tx *sql.Tx, noteID int64, sourceHash string, chunks []string) error {
	if _, err := tx.Exec(
		`DELETE FROM rag_chunks WHERE source_kind = ? AND source_id = ?`,
		SourceKindNote, noteID,
	); err != nil {
		return fmt.Errorf("delete rag chunks: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	for index, text := range chunks {
		if _, err := tx.Exec(
			`INSERT INTO rag_chunks (source_kind, source_id, chunk_index, text, source_hash, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			SourceKindNote, noteID, index, text, sourceHash, now, now,
		); err != nil {
			return fmt.Errorf("insert rag chunk: %w", err)
		}
	}
	return nil
}
