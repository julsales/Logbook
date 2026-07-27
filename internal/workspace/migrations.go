package workspace

import (
	"database/sql"
	"errors"
	"fmt"

	sqlitemigrations "logbook/migrations/sqlite"
)

var ErrUnsupportedSchemaVersion = errors.New("unsupported workspace schema version")

func (w *Workspace) migrate() error {
	currentVersion, err := readUserVersionDB(w.db)
	if err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}
	latestVersion := sqlitemigrations.Migrations[len(sqlitemigrations.Migrations)-1].Version
	if currentVersion > latestVersion {
		return fmt.Errorf("%w: database is v%d, latest supported is v%d", ErrUnsupportedSchemaVersion, currentVersion, latestVersion)
	}

	if _, err := w.db.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL; PRAGMA cache_size = 10000;`); err != nil {
		return fmt.Errorf("configure workspace database: %w", err)
	}

	tx, err := w.db.Begin()
	if err != nil {
		return fmt.Errorf("begin workspace migration: %w", err)
	}
	defer tx.Rollback()

	transactionVersion, err := readUserVersion(tx)
	if err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}
	if transactionVersion != currentVersion {
		return fmt.Errorf("workspace schema version changed during migration: was v%d, now v%d", currentVersion, transactionVersion)
	}

	for _, m := range sqlitemigrations.Migrations {
		if m.Version <= currentVersion {
			continue
		}
		if err := applyMigration(tx, m); err != nil {
			return fmt.Errorf("apply migration v%d: %w", m.Version, err)
		}
		if err := setUserVersion(tx, m.Version); err != nil {
			return fmt.Errorf("set user_version after v%d: %w", m.Version, err)
		}
	}

	if err := ensureWorkspaceFilesPathColumn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit workspace migration: %w", err)
	}

	return nil
}

func applyMigration(tx *sql.Tx, migration sqlitemigrations.Migration) error {
	if migration.Version == 2 {
		// v2 predates versioned reconciliation migrations and may already be
		// partially present. Add its columns idempotently instead of executing
		// migration.SQL; later migrations execute their embedded SQL normally.
		columns := []struct {
			name       string
			definition string
		}{
			{name: "content_hash", definition: "TEXT NOT NULL DEFAULT ''"},
			{name: "file_status", definition: "TEXT NOT NULL DEFAULT 'ok'"},
			{name: "last_reconciled_at", definition: "TEXT NOT NULL DEFAULT ''"},
		}
		for _, column := range columns {
			if err := ensureColumn(tx, "notes", column.name, column.definition); err != nil {
				return err
			}
		}
		return nil
	}
	_, err := tx.Exec(migration.SQL)
	return err
}

func ensureColumn(tx *sql.Tx, table string, column string, definition string) error {
	rows, err := tx.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return fmt.Errorf("inspect %s columns: %w", table, err)
	}
	found := false
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			rows.Close()
			return fmt.Errorf("scan %s columns: %w", table, err)
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close %s column inspection: %w", table, err)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("inspect %s columns: %w", table, err)
	}
	if found {
		return nil
	}
	if _, err := tx.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + definition); err != nil {
		return fmt.Errorf("add %s.%s: %w", table, column, err)
	}
	return nil
}

func readUserVersion(tx *sql.Tx) (int, error) {
	var version int
	err := tx.QueryRow(`PRAGMA user_version`).Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("read user_version: %w", err)
	}
	return version, nil
}

func readUserVersionDB(db *sql.DB) (int, error) {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return 0, fmt.Errorf("read user_version: %w", err)
	}
	return version, nil
}

func setUserVersion(tx *sql.Tx, version int) error {
	if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, version)); err != nil {
		return err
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
