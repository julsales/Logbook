package studyactions

import (
	"database/sql"
	"fmt"
	"time"
)

type artifactDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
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
