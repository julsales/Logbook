package studyactions

import (
	"database/sql"
	"fmt"
	"time"
)

type artifactDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db artifactDatabase
}

func newRepository(db artifactDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) insert(noteID int64, kind, markdown, sourceHash string) (Artifact, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`INSERT INTO ai_study_artifacts (note_id, kind, markdown, source_hash, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		noteID, kind, markdown, sourceHash, now, now,
	)
	if err != nil {
		return Artifact{}, fmt.Errorf("insert study artifact: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Artifact{}, fmt.Errorf("resolve study artifact id: %w", err)
	}
	return Artifact{
		ID:         id,
		NoteID:     noteID,
		Kind:       kind,
		Markdown:   markdown,
		SourceHash: sourceHash,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (r *repository) get(id int64) (Artifact, error) {
	row := r.db.QueryRow(
		`SELECT id, note_id, kind, markdown, source_hash, created_at, updated_at
		 FROM ai_study_artifacts WHERE id = ?`,
		id,
	)
	var artifact Artifact
	if err := row.Scan(
		&artifact.ID,
		&artifact.NoteID,
		&artifact.Kind,
		&artifact.Markdown,
		&artifact.SourceHash,
		&artifact.CreatedAt,
		&artifact.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return Artifact{}, ErrNotFound
		}
		return Artifact{}, fmt.Errorf("get study artifact: %w", err)
	}
	return artifact, nil
}

func (r *repository) delete(id, noteID int64, kind string) error {
	result, err := r.db.Exec(
		`DELETE FROM ai_study_artifacts WHERE id = ? AND note_id = ? AND kind = ?`,
		id, noteID, kind,
	)
	if err != nil {
		return fmt.Errorf("delete study artifact: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete study artifact: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
