package rag

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

type tokenEmbedder struct {
	calls int
	texts []string
}

func (e *tokenEmbedder) Embed(_ context.Context, _ string, texts []string) ([][]float32, error) {
	e.calls++
	e.texts = append(e.texts, texts...)
	out := make([][]float32, len(texts))
	for i, text := range texts {
		out[i] = tokenVector(text)
	}
	return out, nil
}

func tokenVector(text string) []float32 {
	switch {
	case strings.Contains(text, "TOKEN_A_ONLY"):
		return []float32{1, 0, 0}
	case strings.Contains(text, "TOKEN_B_ONLY"):
		return []float32{0, 1, 0}
	default:
		return []float32{0, 0, 1}
	}
}

func indexAndEmbed(t *testing.T, service *Service, note notes.Note) {
	t.Helper()
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote(%d) error = %v", note.ID, err)
	}
	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote(%d) error = %v", note.ID, err)
	}
}

func TestRetrieve_returnsMatchingNoteAndNotOtherToken(t *testing.T) {
	service, noteService, _ := newTestService(t)
	embedder := &tokenEmbedder{}
	service.embedder = embedder

	first, err := noteService.Create("Note A", "TOKEN_A_ONLY lives in mitochondria.")
	if err != nil {
		t.Fatalf("Create(A) error = %v", err)
	}
	second, err := noteService.Create("Note B", "TOKEN_B_ONLY lives in chloroplasts.")
	if err != nil {
		t.Fatalf("Create(B) error = %v", err)
	}
	indexAndEmbed(t, service, first)
	indexAndEmbed(t, service, second)

	hits, err := service.Retrieve(context.Background(), "What about TOKEN_A_ONLY?", 8)
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("Retrieve() returned no hits")
	}

	foundA := false
	for _, hit := range hits {
		if strings.Contains(hit.Text, "TOKEN_B_ONLY") {
			t.Fatalf("hit leaked unretrieved note B token: %+v", hit)
		}
		if strings.Contains(hit.Text, "TOKEN_A_ONLY") {
			foundA = true
			if hit.SourceKind != SourceKindNote {
				t.Fatalf("hit.SourceKind = %q, want %q", hit.SourceKind, SourceKindNote)
			}
			if hit.SourceID != first.ID {
				t.Fatalf("hit.SourceID = %d, want %d", hit.SourceID, first.ID)
			}
			if hit.Title != "Note A" {
				t.Fatalf("hit.Title = %q, want %q", hit.Title, "Note A")
			}
			if hit.ChunkID == 0 {
				t.Fatal("hit.ChunkID = 0, want persisted chunk id")
			}
			if hit.Score <= 0 {
				t.Fatalf("hit.Score = %v, want > 0", hit.Score)
			}
		}
	}
	if !foundA {
		t.Fatalf("Retrieve() missing note A token, hits=%+v", hits)
	}
}

func TestRetrieve_respectsLimit(t *testing.T) {
	service, noteService, _ := newTestService(t)
	embedder := &tokenEmbedder{}
	service.embedder = embedder

	note, err := noteService.Create("Many", "TOKEN_A_ONLY one.\n\nTOKEN_A_ONLY two.\n\nTOKEN_A_ONLY three.\n\nTOKEN_A_ONLY four.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	indexAndEmbed(t, service, note)

	hits, err := service.Retrieve(context.Background(), "TOKEN_A_ONLY", 2)
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("Retrieve() len = %d, want 2", len(hits))
	}
}

func TestRetrieve_emptyQuerySkipsEmbedder(t *testing.T) {
	service, noteService, _ := newTestService(t)
	embedder := &tokenEmbedder{}
	service.embedder = embedder

	note, err := noteService.Create("Indexed", "TOKEN_A_ONLY body.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	indexAndEmbed(t, service, note)
	callsAfterIndex := embedder.calls

	hits, err := service.Retrieve(context.Background(), "   ", 8)
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("empty query hits = %d, want 0", len(hits))
	}
	if embedder.calls != callsAfterIndex {
		t.Fatalf("empty query called Embedder %d extra times", embedder.calls-callsAfterIndex)
	}
}

func TestRetrieve_logsOmitQueryAndChunkText(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(provider, logger)
	embedder := &tokenEmbedder{}
	service.embedder = embedder

	const plantedChunk = "SECRET_RETRIEVE_CHUNK_token"
	const plantedQuery = "SECRET_RETRIEVE_QUERY_token TOKEN_A_ONLY"
	note, err := noteService.Create("Secret", "TOKEN_A_ONLY "+plantedChunk)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	indexAndEmbed(t, service, note)

	if _, err := service.Retrieve(context.Background(), plantedQuery, 8); err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}

	out := buf.String()
	if strings.Contains(out, plantedChunk) {
		t.Fatalf("log leaked chunk text: %s", out)
	}
	if strings.Contains(out, plantedQuery) {
		t.Fatalf("log leaked query text: %s", out)
	}
	if strings.Contains(out, "SECRET_RETRIEVE") {
		t.Fatalf("log leaked planted token: %s", out)
	}
	if !strings.Contains(out, ai.EmbedModel) && !strings.Contains(out, `"note_id"`) {
		t.Fatalf("log should include model or note_id: %s", out)
	}
}

func TestRetrieve_skipsNotesInTheTrash(t *testing.T) {
	service, noteService, _ := newTestService(t)
	service.embedder = &tokenEmbedder{}

	trashed, err := noteService.Create("Note A", "TOKEN_A_ONLY lives in mitochondria.")
	if err != nil {
		t.Fatalf("Create(A) error = %v", err)
	}
	indexAndEmbed(t, service, trashed)
	if _, err := noteService.TrashNote(trashed.ID, time.Now()); err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}

	hits, err := service.Retrieve(context.Background(), "What about TOKEN_A_ONLY?", 8)
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	for _, hit := range hits {
		if hit.SourceKind == SourceKindNote && hit.SourceID == trashed.ID {
			t.Fatalf("Retrieve() returned a note in the trash: %+v", hit)
		}
	}
}

func TestRetrieve_skipsNotesDeletedForeverBeforeTheNextSync(t *testing.T) {
	service, noteService, _ := newTestService(t)
	service.embedder = &tokenEmbedder{}

	deleted, err := noteService.Create("Note A", "TOKEN_A_ONLY lives in mitochondria.")
	if err != nil {
		t.Fatalf("Create(A) error = %v", err)
	}
	indexAndEmbed(t, service, deleted)
	item, err := noteService.TrashNote(deleted.ID, time.Now())
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	if err := noteService.DeleteTrashItem(item.ID); err != nil {
		t.Fatalf("DeleteTrashItem() error = %v", err)
	}

	hits, err := service.Retrieve(context.Background(), "What about TOKEN_A_ONLY?", 8)
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	for _, hit := range hits {
		if hit.SourceKind == SourceKindNote && hit.SourceID == deleted.ID {
			t.Fatalf("Retrieve() returned a note deleted forever: %+v", hit)
		}
	}
}
