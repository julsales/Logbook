package sourcedocs

import (
	"database/sql"
	"fmt"
)

type documentDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db documentDatabase
}

func newRepository(db documentDatabase) *repository {
	return &repository{db: db}
}

// hasSource preserves duplicate rejection across legacy and per-attempt layouts.
func (r *repository) hasSource(hash, base string) (bool, error) {
	var exists bool
	suffix := "/" + base
	err := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM ai_source_documents WHERE content_hash = ? AND substr(rel_path, -length(?)) = ?)`, hash, suffix, suffix).Scan(&exists)
	return exists, err
}

func (r *repository) insert(title, relPath, contentHash string) (Document, error) {
	result, err := r.db.Exec(
		`INSERT INTO ai_source_documents (title, rel_path, content_hash) VALUES (?, ?, ?)`,
		title, relPath, contentHash,
	)
	if err != nil {
		return Document{}, fmt.Errorf("insert source document: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Document{}, fmt.Errorf("resolve source document id: %w", err)
	}
	return r.getRequired(id)
}

func (r *repository) delete(id int64) error {
	if _, err := r.db.Exec(`DELETE FROM ai_source_documents WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete source document: %w", err)
	}
	return nil
}

func (r *repository) get(id int64) (Document, bool, error) {
	var doc Document
	err := r.db.QueryRow(
		`SELECT id, title, rel_path, content_hash, created_at FROM ai_source_documents WHERE id = ?`,
		id,
	).Scan(&doc.ID, &doc.Title, &doc.RelPath, &doc.ContentHash, &doc.CreatedAt)
	if err == sql.ErrNoRows {
		return Document{}, false, nil
	}
	if err != nil {
		return Document{}, false, fmt.Errorf("get source document: %w", err)
	}
	return doc, true, nil
}

func (r *repository) getRequired(id int64) (Document, error) {
	doc, found, err := r.get(id)
	if err != nil {
		return Document{}, err
	}
	if !found {
		return Document{}, fmt.Errorf("source document not found")
	}
	return doc, nil
}

func (r *repository) getByRelPath(relPath string) (Document, bool, error) {
	var doc Document
	err := r.db.QueryRow(
		`SELECT id, title, rel_path, content_hash, created_at FROM ai_source_documents WHERE rel_path = ?`,
		relPath,
	).Scan(&doc.ID, &doc.Title, &doc.RelPath, &doc.ContentHash, &doc.CreatedAt)
	if err == sql.ErrNoRows {
		return Document{}, false, nil
	}
	if err != nil {
		return Document{}, false, fmt.Errorf("get source document by rel_path: %w", err)
	}
	return doc, true, nil
}
