package rag

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"logbook/internal/testing/dbtest"
)

func insertKBDocument(t *testing.T, fixture *dbtest.WorkspaceFixture, title, hash string) int64 {
	t.Helper()
	result, err := fixture.DB().Exec(
		`INSERT INTO ai_source_documents (title, rel_path, content_hash) VALUES (?, ?, ?)`,
		title, "kb/test/"+hash+".pdf", hash,
	)
	if err != nil {
		t.Fatalf("insert ai_source_documents: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("kb document id: %v", err)
	}
	return id
}

func TestIndexKB_retrieveReturnsKBHitAndNotesListUnchanged(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &tokenEmbedder{}
	service.embedder = embedder

	note, err := noteService.Create("Regular note", "A normal notebook entry.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	before, err := noteService.List()
	if err != nil {
		t.Fatalf("List() before error = %v", err)
	}

	const kbToken = "TOKEN_A_ONLY"
	kbID := insertKBDocument(t, fixture, "Supplemental PDF", "kb-hash-1")
	if err := service.IndexKB(kbID, "Supplemental PDF", kbToken+" extracted reference text.", "kb-hash-1"); err != nil {
		t.Fatalf("IndexKB() error = %v", err)
	}
	if err := service.EmbedKB(context.Background(), kbID); err != nil {
		t.Fatalf("EmbedKB() error = %v", err)
	}

	after, err := noteService.List()
	if err != nil {
		t.Fatalf("List() after error = %v", err)
	}
	if len(after) != len(before) {
		t.Fatalf("notes.List() count = %d, want %d (KB must not become a note)", len(after), len(before))
	}
	foundNote := false
	for _, summary := range after {
		if summary.ID == note.ID {
			foundNote = true
		}
		if strings.Contains(summary.Title, "Supplemental") {
			t.Fatalf("notes.List() included KB title %q", summary.Title)
		}
	}
	if !foundNote {
		t.Fatal("expected original note to remain in List()")
	}

	hits, err := service.Retrieve(context.Background(), kbToken+" question", 8)
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	foundKB := false
	for _, hit := range hits {
		if hit.SourceKind == SourceKindKB && hit.SourceID == kbID && strings.Contains(hit.Text, kbToken) {
			foundKB = true
			if hit.Title != "Supplemental PDF" {
				t.Fatalf("hit.Title = %q, want Supplemental PDF", hit.Title)
			}
		}
	}
	if !foundKB {
		t.Fatalf("Retrieve() missing kb hit: %+v", hits)
	}
}

func TestIndexKB_logsOmitKBBody(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(provider, logger)
	service.embedder = &tokenEmbedder{}

	const planted = "SECRET_KB_BODY_token_xyz"
	kbID := insertKBDocument(t, fixture, "Secret KB", "kb-secret")
	if err := service.IndexKB(kbID, "Secret KB", planted+" TOKEN_A_ONLY", "kb-secret"); err != nil {
		t.Fatalf("IndexKB() error = %v", err)
	}
	if err := service.EmbedKB(context.Background(), kbID); err != nil {
		t.Fatalf("EmbedKB() error = %v", err)
	}

	out := buf.String()
	if strings.Contains(out, planted) {
		t.Fatalf("log leaked KB body: %s", out)
	}
	if strings.Contains(out, "SECRET_KB") {
		t.Fatalf("log leaked planted token: %s", out)
	}
}
