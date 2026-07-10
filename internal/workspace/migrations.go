package workspace

import (
	"database/sql"
	"fmt"

	sqlitemigrations "logbook/migrations/sqlite"
)

func (w *Workspace) migrate() error {
	if _, err := w.db.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL; PRAGMA cache_size = 10000;`); err != nil {
		return fmt.Errorf("configure workspace database: %w", err)
	}

	tx, err := w.db.Begin()
	if err != nil {
		return fmt.Errorf("begin workspace migration: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(sqlitemigrations.PhaseOneSchema()); err != nil {
		return fmt.Errorf("apply workspace migration: %w", err)
	}
	if err := ensureWorkspaceFilesPathColumn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit workspace migration: %w", err)
	}

	return nil
}

func ensureWorkspaceFilesPathColumn(tx *sql.Tx) error {
	rows, err := tx.Query(`PRAGMA table_info(workspaces)`)
	if err != nil {
		return fmt.Errorf("inspect workspace migration: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name string
		var columnType string
		var notNull int
		var defaultValue any
		var pk int
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			return fmt.Errorf("scan workspace migration: %w", err)
		}
		if name == "files_path" {
			return rows.Err()
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("inspect workspace migration: %w", err)
	}

	if _, err := tx.Exec(`ALTER TABLE workspaces ADD COLUMN files_path TEXT NOT NULL DEFAULT ''`); err != nil {
		return fmt.Errorf("add workspace files path: %w", err)
	}

	return nil
}
