package rag

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

func newTestService(t *testing.T) (*Service, *notes.Service, *dbtest.WorkspaceFixture) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	service := NewService(provider, nil)
	return service, noteService, fixture
}

func listChunkTexts(t *testing.T, fixture *dbtest.WorkspaceFixture, sourceID int64) []string {
	t.Helper()
	rows, err := fixture.DB().Query(
		`SELECT text FROM rag_chunks WHERE source_kind = ? AND source_id = ? ORDER BY chunk_index ASC`,
		SourceKindNote, sourceID,
	)
	if err != nil {
		t.Fatalf("query rag_chunks: %v", err)
	}
	defer rows.Close()

	var texts []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatalf("scan rag_chunks.text: %v", err)
		}
		texts = append(texts, text)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate rag_chunks: %v", err)
	}
	return texts
}

func listSourceHashes(t *testing.T, fixture *dbtest.WorkspaceFixture, sourceID int64) []string {
	t.Helper()
	rows, err := fixture.DB().Query(
		`SELECT DISTINCT source_hash FROM rag_chunks WHERE source_kind = ? AND source_id = ?`,
		SourceKindNote, sourceID,
	)
	if err != nil {
		t.Fatalf("query source_hash: %v", err)
	}
	defer rows.Close()

	var hashes []string
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			t.Fatalf("scan source_hash: %v", err)
		}
		hashes = append(hashes, hash)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate source_hash: %v", err)
	}
	return hashes
}

func TestIndexNote_persistsChunksForNoteTokens(t *testing.T) {
	service, noteService, fixture := newTestService(t)

	const uniqueToken = "UNIQUE_NOTE_TOKEN_alpha_42"
	note, err := noteService.Create("Cells", "# Biology\n\n"+uniqueToken+"\n\nSupporting detail.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote() error = %v", err)
	}

	texts := listChunkTexts(t, fixture, note.ID)
	if len(texts) == 0 {
		t.Fatal("expected rag_chunks rows for note")
	}

	combined := strings.Join(texts, "\n")
	if !strings.Contains(combined, uniqueToken) {
		t.Fatalf("stored chunks missing unique token %q: %v", uniqueToken, texts)
	}

	var count int
	if err := fixture.DB().QueryRow(
		`SELECT COUNT(*) FROM rag_chunks WHERE source_kind = ? AND source_id = ?`,
		SourceKindNote, note.ID,
	).Scan(&count); err != nil {
		t.Fatalf("count rag_chunks: %v", err)
	}
	if count != len(texts) {
		t.Fatalf("rag_chunks count = %d, chunk texts = %d", count, len(texts))
	}
}

func TestIndexNote_secondNoteTokenNotInFirstNoteChunks(t *testing.T) {
	service, noteService, fixture := newTestService(t)

	const firstToken = "FIRST_NOTE_TOKEN_only"
	const secondToken = "SECOND_NOTE_TOKEN_only"

	first, err := noteService.Create("First", firstToken+"\n\nFirst body.")
	if err != nil {
		t.Fatalf("Create(first) error = %v", err)
	}
	second, err := noteService.Create("Second", secondToken+"\n\nSecond body.")
	if err != nil {
		t.Fatalf("Create(second) error = %v", err)
	}

	if err := service.IndexNote(first); err != nil {
		t.Fatalf("IndexNote(first) error = %v", err)
	}
	if err := service.IndexNote(second); err != nil {
		t.Fatalf("IndexNote(second) error = %v", err)
	}

	firstTexts := strings.Join(listChunkTexts(t, fixture, first.ID), "\n")
	if strings.Contains(firstTexts, secondToken) {
		t.Fatalf("first note chunks leaked second note token %q", secondToken)
	}
}

func TestIndexNote_reindexUpdatesChunksAndSourceHash(t *testing.T) {
	service, noteService, fixture := newTestService(t)

	note, err := noteService.Create("Editable", "Original body token ORIGINAL_ONLY.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote(original) error = %v", err)
	}

	originalTexts := listChunkTexts(t, fixture, note.ID)
	originalHashes := listSourceHashes(t, fixture, note.ID)
	if len(originalHashes) != 1 {
		t.Fatalf("original source_hash count = %d, want 1", len(originalHashes))
	}

	updated := notes.Note{
		ID:           note.ID,
		BodyMarkdown: "Revised body token REVISED_ONLY.",
		ContentHash:  "revised-hash-b",
	}
	if err := service.IndexNote(updated); err != nil {
		t.Fatalf("IndexNote(revised) error = %v", err)
	}

	revisedTexts := listChunkTexts(t, fixture, note.ID)
	revisedHashes := listSourceHashes(t, fixture, note.ID)
	if len(revisedHashes) != 1 || revisedHashes[0] != "revised-hash-b" {
		t.Fatalf("source_hash after reindex = %v, want [revised-hash-b]", revisedHashes)
	}

	combined := strings.Join(revisedTexts, "\n")
	if strings.Contains(combined, "ORIGINAL_ONLY") {
		t.Fatalf("reindexed chunks still contain original token")
	}
	if !strings.Contains(combined, "REVISED_ONLY") {
		t.Fatalf("reindexed chunks missing revised token")
	}
	if strings.Join(originalTexts, "|") == strings.Join(revisedTexts, "|") {
		t.Fatal("reindexed chunks unchanged from original")
	}
}

func TestIndexNote_emptyBodyRemovesChunks(t *testing.T) {
	service, noteService, fixture := newTestService(t)

	note, err := noteService.Create("Clearable", "Body to clear.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote(body) error = %v", err)
	}
	if len(listChunkTexts(t, fixture, note.ID)) == 0 {
		t.Fatal("expected chunks before empty reindex")
	}

	empty := notes.Note{ID: note.ID, BodyMarkdown: "   ", ContentHash: "empty-hash"}
	if err := service.IndexNote(empty); err != nil {
		t.Fatalf("IndexNote(empty) error = %v", err)
	}
	if texts := listChunkTexts(t, fixture, note.ID); len(texts) != 0 {
		t.Fatalf("empty body chunk count = %d, want 0", len(texts))
	}
}

func TestIndexNote_logsOmitNoteBodies(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(provider, logger)

	const plantedBody = "SECRET_NOTE_BODY_chunking_xyz"
	note, err := noteService.Create("Secret", plantedBody)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote() error = %v", err)
	}

	out := buf.String()
	if strings.Contains(out, plantedBody) {
		t.Fatalf("log leaked note body %q: %s", plantedBody, out)
	}
	for _, chunk := range Chunk(plantedBody) {
		if chunk != "" && strings.Contains(out, chunk) {
			t.Fatalf("log leaked chunk text %q: %s", chunk, out)
		}
	}
	if !strings.Contains(out, `"note_id"`) {
		t.Fatalf("log should include note_id: %s", out)
	}
}

func TestIndexNote_failedReindexKeepsPreviousChunks(t *testing.T) {
	service, noteService, fixture := newTestService(t)

	const originalToken = "ORIGINAL_KEEP_TOKEN"
	note, err := noteService.Create("Atomic", originalToken+"\n\nKeep this chunk.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote(original) error = %v", err)
	}
	originalTexts := listChunkTexts(t, fixture, note.ID)
	if len(originalTexts) == 0 {
		t.Fatal("expected chunks before failed reindex")
	}

	if _, err := fixture.DB().Exec(`
CREATE TEMP TRIGGER rag_chunks_fail_insert
BEFORE INSERT ON rag_chunks
BEGIN
  SELECT RAISE(ABORT, 'forced insert failure');
END;`); err != nil {
		t.Fatalf("create failing insert trigger: %v", err)
	}

	revised := notes.Note{
		ID:           note.ID,
		BodyMarkdown: "REVISED_DROP_TOKEN\n\nShould not persist.",
		ContentHash:  "revised-hash-fail",
	}
	if err := service.IndexNote(revised); err == nil {
		t.Fatal("IndexNote(revised) error = nil, want insert failure")
	}

	kept := listChunkTexts(t, fixture, note.ID)
	if strings.Join(kept, "|") != strings.Join(originalTexts, "|") {
		t.Fatalf("chunks after failed reindex = %v, want original %v", kept, originalTexts)
	}
	combined := strings.Join(kept, "\n")
	if !strings.Contains(combined, originalToken) {
		t.Fatalf("failed reindex dropped original token %q: %v", originalToken, kept)
	}
	if strings.Contains(combined, "REVISED_DROP_TOKEN") {
		t.Fatalf("failed reindex persisted revised token: %v", kept)
	}
}
