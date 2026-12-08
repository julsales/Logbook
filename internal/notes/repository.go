package notes

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type repository struct {
	db noteDatabase
}

type noteDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

func newRepository(db noteDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) create(title string, body string, source string) (Note, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`INSERT INTO notes (title, body_markdown, source_type, source_path, content_hash, file_status, last_reconciled_at, created_at, updated_at) VALUES (?, ?, ?, '', '', 'ok', '', ?, ?)`,
		title,
		body,
		source,
		now,
		now,
	)
	if err != nil {
		return Note{}, fmt.Errorf("insert note: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Note{}, fmt.Errorf("resolve note id: %w", err)
	}

	return Note{ID: id, Title: title, BodyMarkdown: body, Source: source, ContentHash: "", FileStatus: FileOK, CreatedAt: now, UpdatedAt: now}, nil
}

func (r *repository) updateSourcePath(id int64, sourcePath string) error {
	if _, err := r.db.Exec(`UPDATE notes SET source_path = ? WHERE id = ?`, sourcePath, id); err != nil {
		return fmt.Errorf("update note source path: %w", err)
	}
	return nil
}

func (r *repository) get(id int64) (Note, error) {
	var note Note
	err := r.db.QueryRow(
		`SELECT id, title, body_markdown, source_type, source_path, COALESCE(content_hash,''), COALESCE(file_status,'ok'), COALESCE(last_reconciled_at,''), created_at, updated_at FROM notes WHERE id = ?`,
		id,
	).Scan(&note.ID, &note.Title, &note.BodyMarkdown, &note.Source, &note.SourcePath, &note.ContentHash, &note.FileStatus, &note.LastReconciledAt, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		return Note{}, fmt.Errorf("get note: %w", err)
	}
	return note, nil
}

func (r *repository) findBySourcePath(sourcePath string) (Note, bool, error) {
	var note Note
	err := r.db.QueryRow(
		`SELECT id, title, body_markdown, source_type, source_path, COALESCE(content_hash,''), COALESCE(file_status,'ok'), COALESCE(last_reconciled_at,''), created_at, updated_at FROM notes WHERE source_path = ?`,
		sourcePath,
	).Scan(&note.ID, &note.Title, &note.BodyMarkdown, &note.Source, &note.SourcePath, &note.ContentHash, &note.FileStatus, &note.LastReconciledAt, &note.CreatedAt, &note.UpdatedAt)
	if err == sql.ErrNoRows {
		return Note{}, false, nil
	}
	if err != nil {
		return Note{}, false, fmt.Errorf("find note by source path: %w", err)
	}
	return note, true, nil
}

func (r *repository) update(id int64, title string, body string) (Note, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(`UPDATE notes SET title = ?, body_markdown = ?, updated_at = ? WHERE id = ?`, title, body, now, id); err != nil {
		return Note{}, fmt.Errorf("update note: %w", err)
	}

	note, err := r.get(id)
	if err != nil {
		return Note{}, err
	}
	return note, nil
}

func (r *repository) updateWithHash(id int64, title string, body string, contentHash string) (Note, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(`UPDATE notes SET title = ?, body_markdown = ?, content_hash = ?, updated_at = ? WHERE id = ?`, title, body, contentHash, now, id); err != nil {
		return Note{}, fmt.Errorf("update note with hash: %w", err)
	}
	return r.get(id)
}

func (r *repository) updateFileStatus(id int64, status FileStatus) error {
	if _, err := r.db.Exec(`UPDATE notes SET file_status = ? WHERE id = ?`, status, id); err != nil {
		return fmt.Errorf("update note file status: %w", err)
	}
	return nil
}

func (r *repository) markReconciled(id int64, status FileStatus) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(`UPDATE notes SET file_status = ?, last_reconciled_at = ? WHERE id = ?`, status, now, id); err != nil {
		return fmt.Errorf("mark note reconciled: %w", err)
	}
	return nil
}

func (r *repository) delete(id int64) error {
	if _, err := r.db.Exec(`DELETE FROM notes WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete note: %w", err)
	}
	return nil
}

func (r *repository) list() ([]Summary, error) {
	rows, err := r.db.Query(`SELECT id, title, body_markdown, source_type, source_path, COALESCE(content_hash,''), COALESCE(file_status,'ok'), updated_at FROM notes WHERE trash_item_id IS NULL ORDER BY updated_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()

	var summaries []Summary
	for rows.Next() {
		var summary Summary
		var body string
		if err := rows.Scan(&summary.ID, &summary.Title, &body, &summary.Source, &summary.SourcePath, &summary.ContentHash, &summary.FileStatus, &summary.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan note summary: %w", err)
		}
		summary.Preview = preview(body)
		summaries = append(summaries, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate note summaries: %w", err)
	}

	return summaries, nil
}

func preview(body string) string {
	cleaned := stripMarkdownSyntax(body)
	trimmed := strings.TrimSpace(cleaned)
	if trimmed == "" {
		return "Empty note"
	}
	runes := []rune(trimmed)
	if len(runes) <= 120 {
		return trimmed
	}
	return string(runes[:120]) + "..."
}

var mdImageLink = regexp.MustCompile(`!?\[([^\]]*)]\([^)]*\)`)
var mdInternalLink = regexp.MustCompile(`!?\[\[([^\]]*)]]`)
var mdHashTag = regexp.MustCompile(`(?:^|\s)#[A-Za-z][\w/-]*`)

func stripMarkdownSyntax(body string) string {
	s := mdImageLink.ReplaceAllString(body, "$1")
	s = mdInternalLink.ReplaceAllString(s, "$1")
	s = mdHashTag.ReplaceAllString(s, "")
	return s
}

func (r *repository) listWithPaths() ([]Note, error) {
	rows, err := r.db.Query(`SELECT id, title, body_markdown, source_type, source_path, COALESCE(content_hash,''), COALESCE(file_status,'ok'), COALESCE(last_reconciled_at,''), created_at, updated_at FROM notes WHERE source_path != ''`)
	if err != nil {
		return nil, fmt.Errorf("list notes with paths: %w", err)
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var note Note
		if err := rows.Scan(&note.ID, &note.Title, &note.BodyMarkdown, &note.Source, &note.SourcePath, &note.ContentHash, &note.FileStatus, &note.LastReconciledAt, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notes: %w", err)
	}

	return notes, nil
}

func (r *repository) paths() ([]NotePath, error) {
	rows, err := r.db.Query(`SELECT id, source_path FROM notes WHERE trash_item_id IS NULL ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list note paths: %w", err)
	}
	defer rows.Close()

	var paths []NotePath
	for rows.Next() {
		var notePath NotePath
		if err := rows.Scan(&notePath.ID, &notePath.SourcePath); err != nil {
			return nil, fmt.Errorf("scan note path: %w", err)
		}
		paths = append(paths, notePath)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate note paths: %w", err)
	}
	return paths, nil
}

// movePath records a note's new file path. The file was just moved by the
// app, so it is known to be in place.
func (r *repository) movePath(id int64, sourcePath string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(`UPDATE notes SET source_path = ?, file_status = 'ok', last_reconciled_at = ? WHERE id = ?`, sourcePath, now, id); err != nil {
		return fmt.Errorf("move note path: %w", err)
	}
	return nil
}

// moveFolder rewrites the path of every note inside oldFolder. The prefix is
// compared with substr, not LIKE, so "%" and "_" in a folder name are literal.
func (r *repository) moveFolder(oldFolder string, newFolder string) error {
	oldPrefix := oldFolder + "/"
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(
		`UPDATE notes SET source_path = ? || substr(source_path, ?), file_status = 'ok', last_reconciled_at = ? WHERE substr(source_path, 1, ?) = ?`,
		newFolder+"/", len([]rune(oldPrefix))+1, now, len([]rune(oldPrefix)), oldPrefix,
	); err != nil {
		return fmt.Errorf("move notes to renamed folder: %w", err)
	}
	return nil
}
