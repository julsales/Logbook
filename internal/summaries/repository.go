package summaries

import (
	"database/sql"
	"fmt"
	"time"
)

type summaryDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db summaryDatabase
}

func newRepository(db summaryDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) get(noteID int64) (Summary, bool, error) {
	var summary Summary
	err := r.db.QueryRow(
		`SELECT note_id, markdown, source_hash, updated_at FROM note_summaries WHERE note_id = ?`,
		noteID,
	).Scan(&summary.NoteID, &summary.Markdown, &summary.SourceHash, &summary.UpdatedAt)
	if err == sql.ErrNoRows {
		return Summary{}, false, nil
	}
	if err != nil {
		return Summary{}, false, fmt.Errorf("get note summary: %w", err)
	}
	return summary, true, nil
}

func (r *repository) upsert(noteID int64, markdown, sourceHash string) (Summary, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(
		`INSERT INTO note_summaries (note_id, markdown, source_hash, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(note_id) DO UPDATE SET
		   markdown = excluded.markdown,
		   source_hash = excluded.source_hash,
		   updated_at = excluded.updated_at`,
		noteID, markdown, sourceHash, now,
	); err != nil {
		return Summary{}, fmt.Errorf("upsert note summary: %w", err)
	}
	return Summary{
		NoteID:     noteID,
		Markdown:   markdown,
		SourceHash: sourceHash,
		UpdatedAt:  now,
	}, nil
}

func (r *repository) delete(noteID int64) error {
	if _, err := r.db.Exec(`DELETE FROM note_summaries WHERE note_id = ?`, noteID); err != nil {
		return fmt.Errorf("delete summary: %w", err)
	}
	return nil
}

func (r *repository) updateMarkdown(noteID int64, markdown string) (Summary, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`UPDATE note_summaries SET markdown = ?, updated_at = ? WHERE note_id = ?`,
		markdown, now, noteID,
	)
	if err != nil {
		return Summary{}, fmt.Errorf("update note summary: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return Summary{}, fmt.Errorf("resolve note summary update: %w", err)
	}
	if rows == 0 {
		return Summary{}, fmt.Errorf("note summary not found")
	}
	return r.getRequired(noteID)
}

func (r *repository) getRequired(noteID int64) (Summary, error) {
	summary, found, err := r.get(noteID)
	if err != nil {
		return Summary{}, err
	}
	if !found {
		return Summary{}, fmt.Errorf("note summary not found")
	}
	return summary, nil
}
