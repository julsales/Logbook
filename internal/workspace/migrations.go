package workspace

import (
	"database/sql"
	"fmt"

	sqlitemigrations "logbook/migrations/sqlite"
)

func (w *Workspace) migrate() error {
	w.db.SetMaxOpenConns(1)

	if _, err := w.db.Exec(`PRAGMA quick_check`); err != nil {
		_ = w.db.Close()
		return fmt.Errorf("database integrity check failed: %w", err)
	}

	if _, err := w.db.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL; PRAGMA cache_size = 10000;`); err != nil {
		return fmt.Errorf("configure database: %w", err)
	}

	return w.applyVersionedMigrations()
}

func (w *Workspace) applyVersionedMigrations() error {
	userVersion, err := readUserVersion(w.db)
	if err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}

	if userVersion > len(sqlitemigrations.Migrations) {
		return fmt.Errorf("database schema version %d is newer than supported version %d", userVersion, len(sqlitemigrations.Migrations))
	}

	for _, migration := range sqlitemigrations.Migrations {
		if migration.Version <= userVersion {
			continue
		}

		tx, err := w.db.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %d (%s): %w", migration.Version, migration.Name, err)
		}

		if _, err := tx.Exec(migration.SQL); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d (%s): %w", migration.Version, migration.Name, err)
		}

		if migration.Version == 1 {
			if err := ensureWorkspaceFilesPathColumn(tx); err != nil {
				tx.Rollback()
				return err
			}
		}

		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, migration.Version)); err != nil {
			tx.Rollback()
			return fmt.Errorf("set user_version to %d: %w", migration.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d (%s): %w", migration.Version, migration.Name, err)
		}
	}

	return nil
}

func readUserVersion(db *sql.DB) (int, error) {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return -1, fmt.Errorf("query user_version: %w", err)
	}
	return version, nil
}

func ensureWorkspaceFilesPathColumn(tx *sql.Tx) error {
	rows, err := tx.Query(`PRAGMA table_info(workspaces)`)
	if err != nil {
		return fmt.Errorf("inspect workspace schema: %w", err)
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
			return fmt.Errorf("scan workspace column: %w", err)
		}
		if name == "files_path" {
			return rows.Err()
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("inspect workspace schema: %w", err)
	}

	if _, err := tx.Exec(`ALTER TABLE workspaces ADD COLUMN files_path TEXT NOT NULL DEFAULT ''`); err != nil {
		return fmt.Errorf("add workspace files_path: %w", err)
	}

	return nil
}