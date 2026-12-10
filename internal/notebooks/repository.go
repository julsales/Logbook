package notebooks

import (
	"database/sql"
	"fmt"
	"time"
)

type metadata struct {
	color       string
	favorite    bool
	favoritedAt string
	outOfReview bool
}

type database interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
}

type repository struct {
	db database
}

func (r repository) all() (map[string]metadata, error) {
	rows, err := r.db.Query(`SELECT folder, color, favorite, favorited_at, out_of_review FROM notebooks`)
	if err != nil {
		return nil, fmt.Errorf("list notebook metadata: %w", err)
	}
	defer rows.Close()

	result := map[string]metadata{}
	for rows.Next() {
		var folder string
		var entry metadata
		if err := rows.Scan(&folder, &entry.color, &entry.favorite, &entry.favoritedAt, &entry.outOfReview); err != nil {
			return nil, fmt.Errorf("scan notebook metadata: %w", err)
		}
		result[folder] = entry
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notebook metadata: %w", err)
	}
	return result, nil
}

func (r repository) ensure(folder string, color string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(`INSERT INTO notebooks (folder, color, created_at) VALUES (?, ?, ?) ON CONFLICT(folder) DO NOTHING`, folder, color, now); err != nil {
		return fmt.Errorf("store notebook: %w", err)
	}
	return nil
}

func (r repository) setColor(folder string, color string) error {
	if err := r.ensure(folder, color); err != nil {
		return err
	}
	if _, err := r.db.Exec(`UPDATE notebooks SET color = ? WHERE folder = ?`, color, folder); err != nil {
		return fmt.Errorf("store notebook colour: %w", err)
	}
	return nil
}

func (r repository) setFavorite(folder string, color string, favorite bool) error {
	if err := r.ensure(folder, color); err != nil {
		return err
	}
	favoritedAt := ""
	if favorite {
		favoritedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if _, err := r.db.Exec(`UPDATE notebooks SET favorite = ?, favorited_at = ? WHERE folder = ?`, favorite, favoritedAt, folder); err != nil {
		return fmt.Errorf("store notebook favourite: %w", err)
	}
	return nil
}

func (r repository) setOutOfReview(folder string, color string, out bool) error {
	if err := r.ensure(folder, color); err != nil {
		return err
	}
	if _, err := r.db.Exec(`UPDATE notebooks SET out_of_review = ? WHERE folder = ?`, out, folder); err != nil {
		return fmt.Errorf("store notebook review choice: %w", err)
	}
	return nil
}

func (r repository) rename(oldFolder string, newFolder string, color string) error {
	if err := r.ensure(oldFolder, color); err != nil {
		return err
	}
	if _, err := r.db.Exec(`DELETE FROM notebooks WHERE folder = ? AND folder != ?`, newFolder, oldFolder); err != nil {
		return fmt.Errorf("clear stale notebook metadata: %w", err)
	}
	if _, err := r.db.Exec(`UPDATE notebooks SET folder = ? WHERE folder = ?`, newFolder, oldFolder); err != nil {
		return fmt.Errorf("rename notebook metadata: %w", err)
	}
	return nil
}

func (r repository) remove(folder string) error {
	if _, err := r.db.Exec(`DELETE FROM notebooks WHERE folder = ?`, folder); err != nil {
		return fmt.Errorf("remove notebook metadata: %w", err)
	}
	return nil
}

func (r repository) restore(folder string, saved Metadata) error {
	if err := r.ensure(folder, saved.Color); err != nil {
		return err
	}
	if _, err := r.db.Exec(`UPDATE notebooks SET color = ?, favorite = ?, favorited_at = ?, out_of_review = ? WHERE folder = ?`, saved.Color, saved.Favorite, saved.FavoritedAt, saved.OutOfReview, folder); err != nil {
		return fmt.Errorf("restore notebook metadata: %w", err)
	}
	return nil
}
