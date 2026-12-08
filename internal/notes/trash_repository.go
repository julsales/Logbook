package notes

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const trashItemColumns = `id, kind, name, original_folder, metadata_json, trashed_at`

func (r *repository) insertTrashItem(kind string, name string, originalFolder string, metadata string, at time.Time) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO trash_items (kind, name, original_folder, metadata_json, trashed_at) VALUES (?, ?, ?, ?, ?)`,
		kind, name, originalFolder, metadata, formatTrashTime(at),
	)
	if err != nil {
		return 0, fmt.Errorf("store trash item: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("resolve trash item id: %w", err)
	}
	return id, nil
}

func formatTrashTime(at time.Time) string {
	return at.UTC().Format(time.RFC3339)
}

func scanTrashItem(scan func(dest ...any) error) (TrashItem, error) {
	var item TrashItem
	err := scan(&item.ID, &item.Kind, &item.Name, &item.OriginalFolder, &item.Metadata, &item.TrashedAt)
	return item, err
}

func (r *repository) trashItem(id int64) (TrashItem, error) {
	item, err := scanTrashItem(r.db.QueryRow(`SELECT `+trashItemColumns+` FROM trash_items WHERE id = ?`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return TrashItem{}, fmt.Errorf("%w: %d", ErrTrashItemNotFound, id)
	}
	if err != nil {
		return TrashItem{}, fmt.Errorf("get trash item: %w", err)
	}
	item.NoteIDs, err = r.trashedNoteIDs(id)
	if err != nil {
		return TrashItem{}, err
	}
	item.NoteCount = len(item.NoteIDs)
	return item, nil
}

func (r *repository) trashItems() ([]TrashItem, error) {
	rows, err := r.db.Query(`SELECT ` + trashItemColumns + ` FROM trash_items ORDER BY trashed_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list trash: %w", err)
	}
	items := []TrashItem{}
	for rows.Next() {
		item, err := scanTrashItem(rows.Scan)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan trash item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate trash: %w", err)
	}
	rows.Close()
	for index := range items {
		if items[index].NoteIDs, err = r.trashedNoteIDs(items[index].ID); err != nil {
			return nil, err
		}
		items[index].NoteCount = len(items[index].NoteIDs)
	}
	return items, nil
}

func (r *repository) trashItemsBefore(cutoff time.Time) ([]int64, error) {
	rows, err := r.db.Query(`SELECT id FROM trash_items WHERE trashed_at < ? ORDER BY id`, formatTrashTime(cutoff))
	if err != nil {
		return nil, fmt.Errorf("list expired trash: %w", err)
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan expired trash: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// trashItemExpired reports whether an item is still in the trash and was
// deleted before cutoff.
func (r *repository) trashItemExpired(itemID int64, cutoff time.Time) (bool, error) {
	var found int
	err := r.db.QueryRow(`SELECT 1 FROM trash_items WHERE id = ? AND trashed_at < ?`, itemID, formatTrashTime(cutoff)).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check expired trash item: %w", err)
	}
	return true, nil
}

func (r *repository) trashedNoteIDs(itemID int64) ([]int64, error) {
	rows, err := r.db.Query(`SELECT id FROM notes WHERE trash_item_id = ? ORDER BY id`, itemID)
	if err != nil {
		return nil, fmt.Errorf("list trashed notes: %w", err)
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan trashed note: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// trashItemOf returns the trash item a note is in, or 0 for a live note.
func (r *repository) trashItemOf(noteID int64) (int64, error) {
	var itemID sql.NullInt64
	if err := r.db.QueryRow(`SELECT trash_item_id FROM notes WHERE id = ?`, noteID).Scan(&itemID); err != nil {
		return 0, fmt.Errorf("get note trash state: %w", err)
	}
	return itemID.Int64, nil
}

func (r *repository) trashNote(noteID int64, itemID int64, sourcePath string) error {
	if _, err := r.db.Exec(`UPDATE notes SET trash_item_id = ?, source_path = ? WHERE id = ?`, itemID, sourcePath, noteID); err != nil {
		return fmt.Errorf("move note to trash: %w", err)
	}
	return nil
}

func (r *repository) restoreNote(noteID int64, sourcePath string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(`UPDATE notes SET trash_item_id = NULL, source_path = ?, last_reconciled_at = ? WHERE id = ?`, sourcePath, now, noteID); err != nil {
		return fmt.Errorf("restore note: %w", err)
	}
	return nil
}

// trashFolder moves the paths of the live notes inside folder under
// trashFolder and ties them to the trash item. Like moveFolder, the prefix is
// compared with substr so "%" and "_" are literal.
func (r *repository) trashFolder(folder string, trashFolder string, itemID int64) error {
	oldPrefix := folder + "/"
	if _, err := r.db.Exec(
		`UPDATE notes SET source_path = ? || substr(source_path, ?), trash_item_id = ? WHERE trash_item_id IS NULL AND substr(source_path, 1, ?) = ?`,
		trashFolder+"/", len([]rune(oldPrefix))+1, itemID, len([]rune(oldPrefix)), oldPrefix,
	); err != nil {
		return fmt.Errorf("move notebook notes to trash: %w", err)
	}
	return nil
}

// restoreFolder brings every note of a trashed folder back, rewriting the
// paths under trashFolder to folder.
func (r *repository) restoreFolder(itemID int64, trashFolder string, folder string) error {
	oldPrefix := trashFolder + "/"
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(
		`UPDATE notes SET source_path = ? || substr(source_path, ?), last_reconciled_at = ? WHERE trash_item_id = ? AND substr(source_path, 1, ?) = ?`,
		folder+"/", len([]rune(oldPrefix))+1, now, itemID, len([]rune(oldPrefix)), oldPrefix,
	); err != nil {
		return fmt.Errorf("restore notebook note paths: %w", err)
	}
	if _, err := r.db.Exec(`UPDATE notes SET trash_item_id = NULL WHERE trash_item_id = ?`, itemID); err != nil {
		return fmt.Errorf("restore notebook notes: %w", err)
	}
	return nil
}

func (r *repository) deleteTrashItem(itemID int64) error {
	if _, err := r.db.Exec(`DELETE FROM trash_items WHERE id = ?`, itemID); err != nil {
		return fmt.Errorf("remove trash item: %w", err)
	}
	return nil
}

// purgeTrashItem deletes the notes of a trash item for good (their
// flashcards, summaries and quizzes go with them) and the item itself.
func (r *repository) purgeTrashItem(itemID int64) error {
	if _, err := r.db.Exec(`DELETE FROM notes WHERE trash_item_id = ?`, itemID); err != nil {
		return fmt.Errorf("delete trashed notes: %w", err)
	}
	return r.deleteTrashItem(itemID)
}
