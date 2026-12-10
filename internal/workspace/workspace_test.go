package workspace

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"logbook/internal/platform"
	sqlitemigrations "logbook/migrations/sqlite"
)

func TestOpenWorkspaceRejectsFutureSchemaWithoutMutation(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "future.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE workspaces (id INTEGER PRIMARY KEY); PRAGMA user_version = 99;`); err != nil {
		t.Fatalf("prepare future database: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := os.Chmod(workspacePath, 0o666); err != nil {
		t.Fatalf("Chmod() error = %v", err)
	}

	if _, err := OpenWorkspace(workspacePath); !errors.Is(err, ErrUnsupportedSchemaVersion) {
		t.Fatalf("OpenWorkspace() error = %v, want ErrUnsupportedSchemaVersion", err)
	}
	assertOwnerRestricted(t, workspacePath)

	db, err = sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("reopen future database: %v", err)
	}
	defer db.Close()
	if columnExists(t, db, "workspaces", "files_path") {
		t.Fatal("future database was mutated before rejection")
	}
}

func TestOpenWorkspaceRejectsCorruptDatabaseWithoutChangingContent(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "corrupt.sqlite3")
	corrupt := []byte("not a sqlite database")
	if err := os.WriteFile(workspacePath, corrupt, 0o666); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := OpenWorkspace(workspacePath); err == nil {
		t.Fatal("OpenWorkspace() accepted corrupt database")
	}
	content, err := os.ReadFile(workspacePath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !bytes.Equal(content, corrupt) {
		t.Fatalf("corrupt database changed before rejection: %q", content)
	}
	assertOwnerRestricted(t, workspacePath)
}

func TestOpenWorkspaceConfiguresActiveConnection(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "configured.sqlite3")
	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	if got := workspace.DB().Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections = %d, want 1", got)
	}
	pragmas := map[string]any{
		"foreign_keys": 1,
		"journal_mode": "wal",
		"cache_size":   10000,
	}
	for pragma, want := range pragmas {
		var got any
		if err := workspace.DB().QueryRow(`PRAGMA ` + pragma).Scan(&got); err != nil {
			t.Fatalf("read PRAGMA %s: %v", pragma, err)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("PRAGMA %s = %v, want %v", pragma, got, want)
		}
	}
}

func TestOpenWorkspaceUpgradesVersionOneAndPreservesData(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "legacy.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	schema, err := os.ReadFile(filepath.Join("..", "..", "migrations", "sqlite", "001_phase_one.sql"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("apply legacy schema: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO workspaces (id, name, path, files_path) VALUES (1, 'Legacy', 'legacy.sqlite3', 'files');
INSERT INTO notes (id, title, body_markdown, source_type, source_path) VALUES (7, 'Preserved', 'body', 'manual', '7-preserved.md');
PRAGMA user_version = 1;
`); err != nil {
		t.Fatalf("prepare legacy data: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	var title string
	if err := workspace.DB().QueryRow(`SELECT title FROM notes WHERE id = 7`).Scan(&title); err != nil {
		t.Fatalf("read preserved note: %v", err)
	}
	if title != "Preserved" {
		t.Fatalf("title = %q, want Preserved", title)
	}
	for _, column := range []string{"content_hash", "file_status", "last_reconciled_at"} {
		if !columnExists(t, workspace.DB(), "notes", column) {
			t.Fatalf("notes.%s missing after migration", column)
		}
	}
	var version int
	if err := workspace.DB().QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if want := sqlitemigrations.Migrations[len(sqlitemigrations.Migrations)-1].Version; version != want {
		t.Fatalf("user_version = %d, want latest %d", version, want)
	}
}

func TestOpenWorkspaceAddsNoteChatSummaryToExistingThreads(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "version9.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	for _, migration := range sqlitemigrations.Migrations {
		if migration.Version > 9 {
			break
		}
		if _, err := db.Exec(migration.SQL); err != nil {
			t.Fatalf("apply migration %d: %v", migration.Version, err)
		}
	}
	if _, err := db.Exec(`
INSERT INTO workspaces (id, name, path, files_path) VALUES (1, 'Existing', 'version9.sqlite3', 'files');
INSERT INTO notes (id, title, body_markdown, source_type, source_path) VALUES (7, 'Cells', 'body', 'manual', '7-cells.md');
INSERT INTO chat_threads (id, note_id) VALUES (3, 7);
INSERT INTO chat_messages (thread_id, role, mode, body) VALUES (3, 'user', 'ask', 'Me chama de Ju.');
PRAGMA user_version = 9;
`); err != nil {
		t.Fatalf("prepare version 9 data: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	var summary string
	var through, messages int64
	if err := workspace.DB().QueryRow(
		`SELECT summary, summary_through_message_id, (SELECT COUNT(*) FROM chat_messages WHERE thread_id = 3) FROM chat_threads WHERE note_id = 7`,
	).Scan(&summary, &through, &messages); err != nil {
		t.Fatalf("read note chat thread: %v", err)
	}
	if summary != "" || through != 0 || messages != 1 {
		t.Fatalf("thread = summary %q through %d with %d messages, want empty, 0 and the kept message", summary, through, messages)
	}
}

func TestOpenWorkspaceKeepsGeneralChatThreadsOnOpenOrderMigration(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "version10.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	for _, migration := range sqlitemigrations.Migrations {
		if migration.Version > 10 {
			break
		}
		if _, err := db.Exec(migration.SQL); err != nil {
			t.Fatalf("apply migration %d: %v", migration.Version, err)
		}
	}
	if _, err := db.Exec(`
INSERT INTO general_chat_threads (id, summary) VALUES (1, '- old'), (2, '');
INSERT INTO general_chat_messages (thread_id, role, body) VALUES (1, 'user', 'first'), (2, 'user', 'second');
PRAGMA user_version = 10;
`); err != nil {
		t.Fatalf("prepare version 10 data: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	var threads, opened, messages int
	var summary string
	if err := workspace.DB().QueryRow(
		`SELECT COUNT(*), SUM(opened_order), (SELECT COUNT(*) FROM general_chat_messages), (SELECT summary FROM general_chat_threads WHERE id = 1) FROM general_chat_threads`,
	).Scan(&threads, &opened, &messages, &summary); err != nil {
		t.Fatalf("read general chat threads: %v", err)
	}
	if threads != 2 || opened != 0 || messages != 2 || summary != "- old" {
		t.Fatalf("threads = %d, opened_order sum = %d, messages = %d, summary = %q; want both threads kept with order 0", threads, opened, messages, summary)
	}
}

func TestOpenWorkspaceCompletesPartiallyAppliedUnversionedMigration(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "partial.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	schema, err := os.ReadFile(filepath.Join("..", "..", "migrations", "sqlite", "001_phase_one.sql"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("apply legacy schema: %v", err)
	}
	if _, err := db.Exec(`ALTER TABLE notes ADD COLUMN content_hash TEXT NOT NULL DEFAULT ''; PRAGMA user_version = 0;`); err != nil {
		t.Fatalf("prepare partial migration: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()
	for _, column := range []string{"content_hash", "file_status", "last_reconciled_at"} {
		if !columnExists(t, workspace.DB(), "notes", column) {
			t.Fatalf("notes.%s missing after partial migration recovery", column)
		}
	}
	var version int
	if err := workspace.DB().QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if want := sqlitemigrations.Migrations[len(sqlitemigrations.Migrations)-1].Version; version != want {
		t.Fatalf("user_version = %d, want latest %d", version, want)
	}
}

func columnExists(t *testing.T, db *sql.DB, table string, column string) bool {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatalf("inspect %s columns: %v", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			t.Fatalf("scan %s columns: %v", table, err)
		}
		if name == column {
			return true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate %s columns: %v", table, err)
	}
	return false
}

func TestDefaultWorkspacePathLivesInUserConfigDir(t *testing.T) {
	path, err := DefaultWorkspacePath()
	if err != nil {
		t.Fatalf("DefaultWorkspacePath() error = %v", err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir() error = %v", err)
	}

	wantDir := filepath.Join(configDir, "Logbook")
	if filepath.Dir(path) != wantDir {
		t.Fatalf("DefaultWorkspacePath() dir = %q, want %q", filepath.Dir(path), wantDir)
	}
	if filepath.Base(path) != "workspace.sqlite3" {
		t.Fatalf("DefaultWorkspacePath() base = %q, want %q", filepath.Base(path), "workspace.sqlite3")
	}
}

func TestDefaultFilesDirLivesBesideDefaultWorkspace(t *testing.T) {
	path, err := DefaultFilesDir()
	if err != nil {
		t.Fatalf("DefaultFilesDir() error = %v", err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir() error = %v", err)
	}

	want := filepath.Join(configDir, "Logbook", "files")
	if path != want {
		t.Fatalf("DefaultFilesDir() = %q, want %q", path, want)
	}
}

func TestOpenWorkspaceCreatesPhaseOneSchema(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := workspace.Close(); err != nil {
			t.Fatalf("workspace.Close() error = %v", err)
		}
	})

	assertTableExists(t, workspace.DB(), "workspaces")
	assertTableExists(t, workspace.DB(), "notes")
	assertTableExists(t, workspace.DB(), "tags")
	assertTableExists(t, workspace.DB(), "note_tags")
	assertTableExists(t, workspace.DB(), "imports")
	assertTableExists(t, workspace.DB(), "attachments")
	assertTableExists(t, workspace.DB(), "exports")
	assertTableExists(t, workspace.DB(), "settings")
	assertTableExists(t, workspace.DB(), "review_items")
	assertTableExists(t, workspace.DB(), "review_logs")
	assertTableExists(t, workspace.DB(), "flashcards")
	assertTableExists(t, workspace.DB(), "quiz_attempts")
	assertTableExists(t, workspace.DB(), "quiz_questions")
	assertTableExists(t, workspace.DB(), "note_summaries")
	assertTableExists(t, workspace.DB(), "ai_study_artifacts")
	assertTableExists(t, workspace.DB(), "ai_source_documents")
	assertTableExists(t, workspace.DB(), "chat_threads")
	assertTableExists(t, workspace.DB(), "chat_messages")
	assertTableExists(t, workspace.DB(), "rag_chunks")
	assertTableExists(t, workspace.DB(), "rag_embeddings")
	assertTableExists(t, workspace.DB(), "general_chat_threads")
	assertTableExists(t, workspace.DB(), "general_chat_messages")
	assertTableExists(t, workspace.DB(), "general_chat_citations")

	assertIndexExists(t, workspace.DB(), "idx_notes_updated_at")
	assertIndexExists(t, workspace.DB(), "idx_notes_source_path")
	assertIndexExists(t, workspace.DB(), "idx_note_tags_tag_id")
	assertIndexExists(t, workspace.DB(), "idx_review_items_due_at")
	assertIndexExists(t, workspace.DB(), "idx_review_logs_item_id")
	assertIndexExists(t, workspace.DB(), "idx_ai_study_artifacts_note_kind")
	assertIndexExists(t, workspace.DB(), "idx_ai_source_documents_rel_path")
	assertIndexExists(t, workspace.DB(), "idx_chat_threads_note_id")
	assertIndexExists(t, workspace.DB(), "idx_chat_messages_thread_created_at")
	assertIndexExists(t, workspace.DB(), "idx_rag_chunks_source")
	assertIndexExists(t, workspace.DB(), "idx_general_chat_messages_thread_created_at")
	assertIndexExists(t, workspace.DB(), "idx_general_chat_citations_message_id")
}

func TestChatSchemaEnforcesConstraints(t *testing.T) {
	t.Run("uniqueNoteID", func(t *testing.T) {
		db := openChatConstraintDB(t)
		noteID := insertChatConstraintNote(t, db, "Unique note")
		if _, err := db.Exec(`INSERT INTO chat_threads (note_id) VALUES (?)`, noteID); err != nil {
			t.Fatalf("insert chat_threads: %v", err)
		}
		if _, err := db.Exec(`INSERT INTO chat_threads (note_id) VALUES (?)`, noteID); err == nil {
			t.Fatal("duplicate chat_threads.note_id error = nil, want UNIQUE rejection")
		} else if !strings.Contains(strings.ToLower(err.Error()), "unique") {
			t.Fatalf("duplicate chat_threads.note_id error = %v, want UNIQUE failure", err)
		}
	})

	t.Run("foreignKeyRejectsMissingNote", func(t *testing.T) {
		db := openChatConstraintDB(t)
		if _, err := db.Exec(`INSERT INTO chat_threads (note_id) VALUES (999999)`); err == nil {
			t.Fatal("chat_threads FK to missing note error = nil, want foreign key rejection")
		}
	})

	t.Run("noteIDNotNull", func(t *testing.T) {
		db := openChatConstraintDB(t)
		if _, err := db.Exec(`INSERT INTO chat_threads (note_id) VALUES (NULL)`); err == nil {
			t.Fatal("chat_threads.note_id NULL error = nil, want NOT NULL rejection")
		}
	})

	t.Run("messageDefaults", func(t *testing.T) {
		db := openChatConstraintDB(t)
		threadID := insertChatConstraintThread(t, db, "Defaults note")
		res, err := db.Exec(`INSERT INTO chat_messages (thread_id, role) VALUES (?, 'user')`, threadID)
		if err != nil {
			t.Fatalf("insert chat_messages with defaults: %v", err)
		}
		messageID, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("message LastInsertId() error = %v", err)
		}
		var mode, body string
		if err := db.QueryRow(`SELECT mode, body FROM chat_messages WHERE id = ?`, messageID).Scan(&mode, &body); err != nil {
			t.Fatalf("read message defaults: %v", err)
		}
		if mode != "ask" {
			t.Fatalf("chat_messages.mode default = %q, want %q", mode, "ask")
		}
		if body != "" {
			t.Fatalf("chat_messages.body default = %q, want empty string", body)
		}
	})

	t.Run("roleNotNull", func(t *testing.T) {
		db := openChatConstraintDB(t)
		threadID := insertChatConstraintThread(t, db, "Role note")
		if _, err := db.Exec(`INSERT INTO chat_messages (thread_id, role) VALUES (?, NULL)`, threadID); err == nil {
			t.Fatal("chat_messages.role NULL error = nil, want NOT NULL rejection")
		}
		if _, err := db.Exec(`INSERT INTO chat_messages (thread_id, body) VALUES (?, 'x')`, threadID); err == nil {
			t.Fatal("chat_messages missing role error = nil, want NOT NULL rejection")
		}
	})

	t.Run("threadIDNotNull", func(t *testing.T) {
		db := openChatConstraintDB(t)
		if _, err := db.Exec(`INSERT INTO chat_messages (thread_id, role) VALUES (NULL, 'user')`); err == nil {
			t.Fatal("chat_messages.thread_id NULL error = nil, want NOT NULL rejection")
		}
	})

	t.Run("foreignKeyRejectsMissingThread", func(t *testing.T) {
		db := openChatConstraintDB(t)
		if _, err := db.Exec(`INSERT INTO chat_messages (thread_id, role) VALUES (999999, 'user')`); err == nil {
			t.Fatal("chat_messages FK to missing thread error = nil, want foreign key rejection")
		}
	})

	t.Run("cascadeDeleteNoteRemovesThreadAndMessages", func(t *testing.T) {
		db := openChatConstraintDB(t)
		noteID := insertChatConstraintNote(t, db, "Cascade note")
		res, err := db.Exec(`INSERT INTO chat_threads (note_id) VALUES (?)`, noteID)
		if err != nil {
			t.Fatalf("insert cascade thread: %v", err)
		}
		threadID, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("cascade thread LastInsertId() error = %v", err)
		}
		if _, err := db.Exec(
			`INSERT INTO chat_messages (thread_id, role, mode, body) VALUES (?, 'assistant', 'explain', 'hello')`,
			threadID,
		); err != nil {
			t.Fatalf("insert cascade message: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM notes WHERE id = ?`, noteID); err != nil {
			t.Fatalf("DELETE note for cascade: %v", err)
		}
		var threadCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM chat_threads WHERE id = ?`, threadID).Scan(&threadCount); err != nil {
			t.Fatalf("count cascaded threads: %v", err)
		}
		if threadCount != 0 {
			t.Fatalf("chat_threads remaining after note delete = %d, want 0 (ON DELETE CASCADE)", threadCount)
		}
		var messageCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM chat_messages WHERE thread_id = ?`, threadID).Scan(&messageCount); err != nil {
			t.Fatalf("count cascaded messages: %v", err)
		}
		if messageCount != 0 {
			t.Fatalf("chat_messages remaining after note delete = %d, want 0 (ON DELETE CASCADE)", messageCount)
		}
	})

	t.Run("cascadeDeleteThreadRemovesMessages", func(t *testing.T) {
		db := openChatConstraintDB(t)
		threadID := insertChatConstraintThread(t, db, "Thread cascade note")
		if _, err := db.Exec(`INSERT INTO chat_messages (thread_id, role, body) VALUES (?, 'user', 'bye')`, threadID); err != nil {
			t.Fatalf("insert message before thread delete: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM chat_threads WHERE id = ?`, threadID); err != nil {
			t.Fatalf("DELETE thread for cascade: %v", err)
		}
		var messageCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM chat_messages WHERE thread_id = ?`, threadID).Scan(&messageCount); err != nil {
			t.Fatalf("count messages after thread delete: %v", err)
		}
		if messageCount != 0 {
			t.Fatalf("chat_messages remaining after thread delete = %d, want 0 (ON DELETE CASCADE)", messageCount)
		}
	})
}

func TestPhaseFiveSchemaEnforcesForeignKeys(t *testing.T) {
	t.Run("cascadeDeleteChunkRemovesEmbedding", func(t *testing.T) {
		db := openChatConstraintDB(t)
		chunkID := insertRAGChunk(t, db, 11, 0)
		insertRAGEmbedding(t, db, chunkID)
		if _, err := db.Exec(`DELETE FROM rag_chunks WHERE id = ?`, chunkID); err != nil {
			t.Fatalf("DELETE rag_chunks: %v", err)
		}
		var embeddings int
		if err := db.QueryRow(`SELECT COUNT(*) FROM rag_embeddings WHERE chunk_id = ?`, chunkID).Scan(&embeddings); err != nil {
			t.Fatalf("count embeddings after chunk delete: %v", err)
		}
		if embeddings != 0 {
			t.Fatalf("rag_embeddings remaining after chunk delete = %d, want 0 (ON DELETE CASCADE)", embeddings)
		}
	})

	t.Run("cascadeDeleteThreadRemovesMessagesAndCitations", func(t *testing.T) {
		db := openChatConstraintDB(t)
		chunkID := insertRAGChunk(t, db, 12, 0)
		insertRAGEmbedding(t, db, chunkID)
		threadID := insertGeneralChatThread(t, db)
		messageID := insertGeneralChatMessage(t, db, threadID)
		insertGeneralChatCitation(t, db, messageID, chunkID)
		if _, err := db.Exec(`DELETE FROM general_chat_threads WHERE id = ?`, threadID); err != nil {
			t.Fatalf("DELETE general_chat_threads: %v", err)
		}
		var messages int
		if err := db.QueryRow(`SELECT COUNT(*) FROM general_chat_messages WHERE thread_id = ?`, threadID).Scan(&messages); err != nil {
			t.Fatalf("count messages after thread delete: %v", err)
		}
		if messages != 0 {
			t.Fatalf("general_chat_messages remaining after thread delete = %d, want 0 (ON DELETE CASCADE)", messages)
		}
		var citations int
		if err := db.QueryRow(`SELECT COUNT(*) FROM general_chat_citations WHERE message_id = ?`, messageID).Scan(&citations); err != nil {
			t.Fatalf("count citations after thread delete: %v", err)
		}
		if citations != 0 {
			t.Fatalf("general_chat_citations remaining after thread delete = %d, want 0 (ON DELETE CASCADE)", citations)
		}
		var chunks int
		if err := db.QueryRow(`SELECT COUNT(*) FROM rag_chunks WHERE id = ?`, chunkID).Scan(&chunks); err != nil {
			t.Fatalf("count chunks after thread delete: %v", err)
		}
		if chunks != 1 {
			t.Fatalf("rag_chunks remaining after thread delete = %d, want 1", chunks)
		}
	})

	t.Run("cascadeDeleteMessageRemovesCitations", func(t *testing.T) {
		db := openChatConstraintDB(t)
		chunkID := insertRAGChunk(t, db, 13, 0)
		threadID := insertGeneralChatThread(t, db)
		messageID := insertGeneralChatMessage(t, db, threadID)
		insertGeneralChatCitation(t, db, messageID, chunkID)
		if _, err := db.Exec(`DELETE FROM general_chat_messages WHERE id = ?`, messageID); err != nil {
			t.Fatalf("DELETE general_chat_messages: %v", err)
		}
		var citations int
		if err := db.QueryRow(`SELECT COUNT(*) FROM general_chat_citations WHERE message_id = ?`, messageID).Scan(&citations); err != nil {
			t.Fatalf("count citations after message delete: %v", err)
		}
		if citations != 0 {
			t.Fatalf("general_chat_citations remaining after message delete = %d, want 0 (ON DELETE CASCADE)", citations)
		}
		var chunks int
		if err := db.QueryRow(`SELECT COUNT(*) FROM rag_chunks WHERE id = ?`, chunkID).Scan(&chunks); err != nil {
			t.Fatalf("count chunks after message delete: %v", err)
		}
		if chunks != 1 {
			t.Fatalf("rag_chunks remaining after message delete = %d, want 1", chunks)
		}
	})

	t.Run("deleteChunkSetsCitationChunkIDNull", func(t *testing.T) {
		db := openChatConstraintDB(t)
		chunkID := insertRAGChunk(t, db, 14, 0)
		insertRAGEmbedding(t, db, chunkID)
		threadID := insertGeneralChatThread(t, db)
		messageID := insertGeneralChatMessage(t, db, threadID)
		citationID := insertGeneralChatCitation(t, db, messageID, chunkID)
		if _, err := db.Exec(`DELETE FROM rag_chunks WHERE id = ?`, chunkID); err != nil {
			t.Fatalf("DELETE rag_chunks for SET NULL: %v", err)
		}
		var remaining sql.NullInt64
		var title string
		if err := db.QueryRow(`SELECT chunk_id, title FROM general_chat_citations WHERE id = ?`, citationID).Scan(&remaining, &title); err != nil {
			t.Fatalf("read citation after chunk delete: %v", err)
		}
		if remaining.Valid {
			t.Fatalf("citation.chunk_id = %d, want NULL (ON DELETE SET NULL)", remaining.Int64)
		}
		if title != "Cells" {
			t.Fatalf("citation.title = %q, want %q after SET NULL", title, "Cells")
		}
		var messages int
		if err := db.QueryRow(`SELECT COUNT(*) FROM general_chat_messages WHERE id = ?`, messageID).Scan(&messages); err != nil {
			t.Fatalf("count messages after chunk delete: %v", err)
		}
		if messages != 1 {
			t.Fatalf("general_chat_messages remaining after chunk delete = %d, want 1", messages)
		}
	})

	t.Run("foreignKeyRejectsMissingParents", func(t *testing.T) {
		db := openChatConstraintDB(t)
		if _, err := db.Exec(`INSERT INTO rag_embeddings (chunk_id, model_id, vector, dims) VALUES (999999, 'nomic-embed-text', ?, 2)`, []byte{1, 2}); err == nil {
			t.Fatal("rag_embeddings FK to missing chunk error = nil, want foreign key rejection")
		}
		if _, err := db.Exec(`INSERT INTO general_chat_messages (thread_id, role) VALUES (999999, 'user')`); err == nil {
			t.Fatal("general_chat_messages FK to missing thread error = nil, want foreign key rejection")
		}
		if _, err := db.Exec(`INSERT INTO general_chat_citations (message_id, source_kind, source_id) VALUES (999999, 'note', 1)`); err == nil {
			t.Fatal("general_chat_citations FK to missing message error = nil, want foreign key rejection")
		}
	})
}

func openChatConstraintDB(t *testing.T) *sql.DB {
	t.Helper()
	workspacePath := filepath.Join(t.TempDir(), "chat-constraints.sqlite3")
	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := workspace.Close(); err != nil {
			t.Fatalf("workspace.Close() error = %v", err)
		}
	})
	return workspace.DB()
}

func insertChatConstraintNote(t *testing.T, db *sql.DB, title string) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO notes (title, body_markdown) VALUES (?, 'body')`, title)
	if err != nil {
		t.Fatalf("insert note: %v", err)
	}
	noteID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("note LastInsertId() error = %v", err)
	}
	return noteID
}

func insertChatConstraintThread(t *testing.T, db *sql.DB, noteTitle string) int64 {
	t.Helper()
	noteID := insertChatConstraintNote(t, db, noteTitle)
	res, err := db.Exec(`INSERT INTO chat_threads (note_id) VALUES (?)`, noteID)
	if err != nil {
		t.Fatalf("insert chat_threads: %v", err)
	}
	threadID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("thread LastInsertId() error = %v", err)
	}
	return threadID
}

func insertRAGChunk(t *testing.T, db *sql.DB, sourceID int64, chunkIndex int) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO rag_chunks (source_kind, source_id, chunk_index, text, source_hash) VALUES ('note', ?, ?, 'chunk text', 'hash')`,
		sourceID,
		chunkIndex,
	)
	if err != nil {
		t.Fatalf("insert rag_chunks: %v", err)
	}
	chunkID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("chunk LastInsertId() error = %v", err)
	}
	return chunkID
}

func insertRAGEmbedding(t *testing.T, db *sql.DB, chunkID int64) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO rag_embeddings (chunk_id, model_id, vector, dims) VALUES (?, 'nomic-embed-text', ?, 2)`,
		chunkID,
		[]byte{1, 2},
	); err != nil {
		t.Fatalf("insert rag_embeddings: %v", err)
	}
}

func insertGeneralChatThread(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO general_chat_threads DEFAULT VALUES`)
	if err != nil {
		t.Fatalf("insert general_chat_threads: %v", err)
	}
	threadID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("general thread LastInsertId() error = %v", err)
	}
	return threadID
}

func insertGeneralChatMessage(t *testing.T, db *sql.DB, threadID int64) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO general_chat_messages (thread_id, role, body) VALUES (?, 'assistant', 'answer')`, threadID)
	if err != nil {
		t.Fatalf("insert general_chat_messages: %v", err)
	}
	messageID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("general message LastInsertId() error = %v", err)
	}
	return messageID
}

func insertGeneralChatCitation(t *testing.T, db *sql.DB, messageID, chunkID int64) int64 {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO general_chat_citations (message_id, source_kind, source_id, chunk_id, title) VALUES (?, 'note', 14, ?, 'Cells')`,
		messageID,
		chunkID,
	)
	if err != nil {
		t.Fatalf("insert general_chat_citations: %v", err)
	}
	citationID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("citation LastInsertId() error = %v", err)
	}
	return citationID
}

func TestCreateWorkspacePersistsMetadata(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	filesDir := filepath.Join(t.TempDir(), "markdown-notes")

	created, err := CreateWorkspaceWithFilesDir(workspacePath, "Research Notes", filesDir)
	if err != nil {
		t.Fatalf("CreateWorkspaceWithFilesDir() error = %v", err)
	}
	if err := created.Close(); err != nil {
		t.Fatalf("created.Close() error = %v", err)
	}

	opened, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := opened.Close(); err != nil {
			t.Fatalf("opened.Close() error = %v", err)
		}
	})

	metadata, err := opened.Metadata()
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}

	if metadata.Name != "Research Notes" {
		t.Fatalf("metadata.Name = %q, want %q", metadata.Name, "Research Notes")
	}
	if metadata.Path != workspacePath {
		t.Fatalf("metadata.Path = %q, want %q", metadata.Path, workspacePath)
	}
	if metadata.FilesPath != filesDir {
		t.Fatalf("metadata.FilesPath = %q, want %q", metadata.FilesPath, filesDir)
	}
	if info, err := os.Stat(filesDir); err != nil || !info.IsDir() {
		t.Fatalf("selected files dir was not created: info=%v err=%v", info, err)
	}
}

func TestCreateDefaultWorkspaceCreatesFilesDirectory(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	created, err := CreateDefaultWorkspace("Default Notes")
	if err != nil {
		t.Fatalf("CreateDefaultWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := created.Close(); err != nil {
			t.Fatalf("created.Close() error = %v", err)
		}
	})

	metadata, err := created.Metadata()
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}

	wantWorkspace := filepath.Join(configDir, "Logbook", "workspace.sqlite3")
	wantFilesDir := filepath.Join(configDir, "Logbook", "files")
	if metadata.Name != "Default Notes" {
		t.Fatalf("metadata.Name = %q, want %q", metadata.Name, "Default Notes")
	}
	if metadata.Path != wantWorkspace {
		t.Fatalf("metadata.Path = %q, want %q", metadata.Path, wantWorkspace)
	}
	if metadata.FilesPath != wantFilesDir {
		t.Fatalf("metadata.FilesPath = %q, want %q", metadata.FilesPath, wantFilesDir)
	}
	if info, err := os.Stat(wantFilesDir); err != nil || !info.IsDir() {
		t.Fatalf("default files dir was not created: info=%v err=%v", info, err)
	}
}

func TestCreateDefaultWorkspaceWithFilesDirUsesSelectedMarkdownDirectory(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	selectedFilesDir := filepath.Join(t.TempDir(), "chosen-md-folder")

	created, err := CreateDefaultWorkspaceWithFilesDir("Default Notes", selectedFilesDir)
	if err != nil {
		t.Fatalf("CreateDefaultWorkspaceWithFilesDir() error = %v", err)
	}
	t.Cleanup(func() {
		if err := created.Close(); err != nil {
			t.Fatalf("created.Close() error = %v", err)
		}
	})

	metadata, err := created.Metadata()
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}

	wantWorkspace := filepath.Join(configDir, "Logbook", "workspace.sqlite3")
	if metadata.Path != wantWorkspace {
		t.Fatalf("metadata.Path = %q, want %q", metadata.Path, wantWorkspace)
	}
	if metadata.FilesPath != selectedFilesDir {
		t.Fatalf("metadata.FilesPath = %q, want %q", metadata.FilesPath, selectedFilesDir)
	}
	if info, err := os.Stat(selectedFilesDir); err != nil || !info.IsDir() {
		t.Fatalf("selected files dir was not created: info=%v err=%v", info, err)
	}
}

func assertTableExists(t *testing.T, db *sql.DB, name string) {
	t.Helper()

	var found string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&found)
	if err != nil {
		t.Fatalf("expected table %q to exist: %v", name, err)
	}
}

func assertIndexExists(t *testing.T, db *sql.DB, name string) {
	t.Helper()

	var found string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'index' AND name = ?`, name).Scan(&found)
	if err != nil {
		t.Fatalf("expected index %q to exist: %v", name, err)
	}
}

func TestOpenWorkspaceRejectsPathTraversal(t *testing.T) {
	vaultDir := t.TempDir()
	_ = filepath.Join(vaultDir, "workspace.sqlite3")

	traversalPath := vaultDir + "/sub/../../" + filepath.Base(vaultDir) + "/workspace.sqlite3"
	if _, err := OpenWorkspace(traversalPath); err == nil {
		t.Fatal("OpenWorkspace() with traversal path error = nil, want rejection")
	}
}

func TestOpenWorkspaceHardensDBPermissions(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := workspace.Close(); err != nil {
			t.Fatalf("workspace.Close() error = %v", err)
		}
	})

	assertOwnerRestricted(t, workspacePath)

	for _, suffix := range []string{"-wal", "-shm"} {
		suffixed := workspacePath + suffix
		if _, err := os.Stat(suffixed); err != nil {
			t.Skipf("Stat(%s) — WAL/SHM not yet created by SQLite: %v", suffix, err)
		}
		assertOwnerRestricted(t, suffixed)
	}
}

func TestOpenWorkspaceDoesNotChangeExistingParentPermissions(t *testing.T) {
	parent := t.TempDir()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(parent, 0o750); err != nil {
			t.Fatalf("Chmod() error = %v", err)
		}
	}
	before, err := platform.AccessControlFingerprint(parent)
	if err != nil {
		t.Fatalf("AccessControlFingerprint() before open: %v", err)
	}

	workspace, err := OpenWorkspace(filepath.Join(parent, "notes.sqlite3"))
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	after, err := platform.AccessControlFingerprint(parent)
	if err != nil {
		t.Fatalf("AccessControlFingerprint() after open: %v", err)
	}
	if before != after {
		t.Fatalf("parent access control changed: before=%q after=%q", before, after)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(parent)
		if err != nil {
			t.Fatalf("Stat() error = %v", err)
		}
		if got := info.Mode().Perm(); got != 0o750 {
			t.Fatalf("parent permissions = %04o, want unchanged 0750", got)
		}
	}
}

func TestOpenWorkspaceRestrictsNewlyCreatedStateDirectory(t *testing.T) {
	root := t.TempDir()
	stateDir := filepath.Join(root, "LogbookState")
	workspacePath := filepath.Join(stateDir, "notes.sqlite3")

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	assertOwnerRestricted(t, stateDir)
	assertOwnerRestricted(t, workspacePath)
}

func assertOwnerRestricted(t *testing.T, path string) {
	t.Helper()
	ok, err := platform.IsRestrictedToCurrentUser(path)
	if err != nil {
		t.Fatalf("IsRestrictedToCurrentUser(%s) error = %v", path, err)
	}
	if !ok {
		t.Fatalf("%s is not restricted to the current user (POSIX 0600 / Windows owner-only ACL)", path)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("Stat(%s) error = %v", path, err)
		}
		want := os.FileMode(0o600)
		if info.IsDir() {
			want = 0o700
		}
		if perm := info.Mode().Perm(); perm != want {
			t.Fatalf("%s POSIX perm = %04o, want %04o", path, perm, want)
		}
	}
}

func TestOpenWorkspaceTurnsQuizAttemptsIntoSavedQuizzes(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "version12.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	for _, migration := range sqlitemigrations.Migrations {
		if migration.Version > 12 {
			break
		}
		if _, err := db.Exec(migration.SQL); err != nil {
			t.Fatalf("apply migration %d: %v", migration.Version, err)
		}
	}
	if _, err := db.Exec(`
INSERT INTO notes (id, title, body_markdown, source_type, source_path) VALUES (7, 'Cells', 'body', 'manual', '7-cells.md');
INSERT INTO quiz_attempts (id, note_id, score, total, completed_at) VALUES (4, 7, 1, 2, '2026-11-02T10:00:00Z'), (9, 7, 0, 1, '');
INSERT INTO quiz_questions (attempt_id, prompt, answer, user_answer, correct, sort_order, enem_area) VALUES
  (4, 'Fill in: ____ makes ATP', 'mitochondria', 'mitochondria', 1, 0, ''),
  (4, 'Fill in: the ____ wall', 'cell', 'plant', 0, 1, ''),
  (9, 'Qual área?', 'Biologia', '', 0, 0, 'natureza');
PRAGMA user_version = 12;
`); err != nil {
		t.Fatalf("prepare version 12 data: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	rows, err := workspace.DB().Query(`SELECT a.id, a.quiz_id, q.note_id, q.kind, q.status, q.title, (SELECT COUNT(*) FROM quiz_items i WHERE i.quiz_id = q.id AND i.type = 'typed') FROM quiz_attempts a JOIN quizzes q ON q.id = a.quiz_id ORDER BY a.id`)
	if err != nil {
		t.Fatalf("read migrated quizzes: %v", err)
	}
	defer rows.Close()
	type migrated struct {
		attempt, quiz, note int64
		kind, status, title string
		items               int
	}
	var got []migrated
	for rows.Next() {
		var m migrated
		if err := rows.Scan(&m.attempt, &m.quiz, &m.note, &m.kind, &m.status, &m.title, &m.items); err != nil {
			t.Fatalf("scan migrated quiz: %v", err)
		}
		got = append(got, m)
	}
	if len(got) != 2 {
		t.Fatalf("migrated attempts = %+v, want both attempts linked to a quiz", got)
	}
	if got[0].note != 7 || got[0].kind != "general" || got[0].status != "saved" || got[0].items != 2 || got[0].title == "" {
		t.Fatalf("first migrated quiz = %+v, want a saved general quiz with the two questions", got[0])
	}
	if got[1].kind != "enem" || got[1].items != 1 || got[0].quiz == got[1].quiz {
		t.Fatalf("second migrated quiz = %+v, want its own ENEM quiz", got[1])
	}
	var userAnswer, itemType string
	var correct int
	if err := workspace.DB().QueryRow(`SELECT user_answer, correct, item_type FROM quiz_questions WHERE attempt_id = 4 AND sort_order = 0`).Scan(&userAnswer, &correct, &itemType); err != nil {
		t.Fatalf("read migrated result: %v", err)
	}
	if userAnswer != "mitochondria" || correct != 1 || itemType != "typed" {
		t.Fatalf("migrated result = %q %d %q, want the old answer kept", userAnswer, correct, itemType)
	}
}

// A database records only the last version it reached, so two migrations with
// the same number, or one numbered below an earlier one, would be skipped on
// some workspaces. This catches two branches taking the same number.
func TestMigrationVersionsOnlyGoUp(t *testing.T) {
	previous := 0
	for _, migration := range sqlitemigrations.Migrations {
		if migration.Version <= previous {
			t.Fatalf("migration v%d comes after v%d", migration.Version, previous)
		}
		previous = migration.Version
	}
}

func TestOpenWorkspaceKeepsEverythingInReviewOnUpgrade(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "version14.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	for _, migration := range sqlitemigrations.Migrations {
		if migration.Version > 14 {
			break
		}
		if _, err := db.Exec(migration.SQL); err != nil {
			t.Fatalf("apply migration %d: %v", migration.Version, err)
		}
	}
	if _, err := db.Exec(`
INSERT INTO workspaces (id, name, path, files_path) VALUES (1, 'Existing', 'version14.sqlite3', 'files');
INSERT INTO notes (id, title, body_markdown, source_type, source_path) VALUES (7, 'Cells', 'body', 'manual', 'Biology/7-cells.md');
INSERT INTO notebooks (folder, color, created_at) VALUES ('Biology', 'moss', '2026-12-01T00:00:00Z');
PRAGMA user_version = 14;
`); err != nil {
		t.Fatalf("prepare version 14 data: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	var notesOut, notebooksOut int
	if err := workspace.DB().QueryRow(
		`SELECT (SELECT COUNT(*) FROM notes WHERE out_of_review != 0), (SELECT COUNT(*) FROM notebooks WHERE out_of_review != 0)`,
	).Scan(&notesOut, &notebooksOut); err != nil {
		t.Fatalf("read review choice: %v", err)
	}
	if notesOut != 0 || notebooksOut != 0 {
		t.Fatalf("upgrade left %d notes and %d notebooks out of review", notesOut, notebooksOut)
	}
}
