package tags

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type repository struct {
	db *sql.DB
}

func newRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func (r *repository) create(name string) (Tag, error) {
	normalized := strings.TrimSpace(name)
	if normalized == "" {
		return Tag{}, fmt.Errorf("tag name is required")
	}
	if existing, err := r.findByName(normalized); err == nil {
		return existing, nil
	} else if err != sql.ErrNoRows {
		return Tag{}, fmt.Errorf("find tag by name: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(`INSERT INTO tags (name, created_at) VALUES (?, ?)`, normalized, now)
	if err != nil {
		return Tag{}, fmt.Errorf("insert tag: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Tag{}, fmt.Errorf("resolve tag id: %w", err)
	}
	return Tag{ID: id, Name: normalized, CreatedAt: now}, nil
}

func (r *repository) attach(noteID int64, tagID int64) error {
	if _, err := r.db.Exec(`INSERT OR IGNORE INTO note_tags (note_id, tag_id) VALUES (?, ?)`, noteID, tagID); err != nil {
		return fmt.Errorf("attach tag: %w", err)
	}
	return nil
}

func (r *repository) detach(noteID int64, tagID int64) error {
	if _, err := r.db.Exec(`DELETE FROM note_tags WHERE note_id = ? AND tag_id = ?`, noteID, tagID); err != nil {
		return fmt.Errorf("detach tag: %w", err)
	}
	return nil
}

func (r *repository) list() ([]Tag, error) {
	rows, err := r.db.Query(`SELECT id, name, created_at FROM tags ORDER BY name ASC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()

	var tags []Tag
	for rows.Next() {
		var tag Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}
	return tags, nil
}

func (r *repository) listForNote(noteID int64) ([]Tag, error) {
	rows, err := r.db.Query(`
SELECT t.id, t.name, t.created_at
FROM tags t
INNER JOIN note_tags nt ON nt.tag_id = t.id
WHERE nt.note_id = ?
ORDER BY t.name ASC, t.id ASC
`, noteID)
	if err != nil {
		return nil, fmt.Errorf("list tags for note: %w", err)
	}
	defer rows.Close()

	var tags []Tag
	for rows.Next() {
		var tag Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan note tag: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate note tags: %w", err)
	}
	return tags, nil
}

func (r *repository) findByName(name string) (Tag, error) {
	var tag Tag
	err := r.db.QueryRow(`SELECT id, name, created_at FROM tags WHERE name = ?`, name).Scan(&tag.ID, &tag.Name, &tag.CreatedAt)
	if err != nil {
		return Tag{}, err
	}
	return tag, nil
}
