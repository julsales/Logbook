package rag

import (
	"context"
	"strings"
	"testing"

	"logbook/internal/ai"
)

func TestEmbedding_usesTaskPrefixesAndTheIndexKey(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder
	service.SetNotes(noteService)
	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if _, err := service.Retrieve(context.Background(), "  what makes ATP?  ", 0); err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}

	if len(embedder.texts) != 2 {
		t.Fatalf("embed calls = %v, want the chunk then the query", embedder.texts)
	}
	for _, text := range embedder.texts[0] {
		if !strings.HasPrefix(text, "search_document: ") {
			t.Fatalf("chunk text %q lacks the document prefix", text)
		}
	}
	if got := embedder.texts[1]; len(got) != 1 || got[0] != "search_query: what makes ATP?" {
		t.Fatalf("query text = %v, want the query prefix", got)
	}
	for _, model := range embedder.models {
		if model != ai.EmbedModel {
			t.Fatalf("Ollama model = %q, want %q (the key is only for storage)", model, ai.EmbedModel)
		}
	}
	stored := listNoteEmbeddings(t, fixture, note.ID)
	if len(stored) == 0 || stored[0].modelID != IndexModelKey {
		t.Fatalf("stored = %+v, want key %q", stored, IndexModelKey)
	}
}

// Workspaces indexed before the prefixes store vectors under the bare model
// id. They are not searched, the sync re-embeds them, and no old row remains.
func TestSyncNotes_replacesVectorsStoredUnderTheOldKey(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder
	service.SetNotes(noteService)
	if _, err := noteService.Create("Cells", "Mitochondria produce ATP."); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if _, err := fixture.DB().Exec(`UPDATE rag_embeddings SET model_id = ?`, ai.EmbedModel); err != nil {
		t.Fatalf("simulate old index: %v", err)
	}
	if hits, err := service.Retrieve(context.Background(), "ATP", 0); err != nil || len(hits) != 0 {
		t.Fatalf("Retrieve() on the old index = %v, %v; want no hits until re-embedded", hits, err)
	}
	if status, err := service.IndexStatus(); err != nil || status.PendingSources != 1 {
		t.Fatalf("IndexStatus() = %+v, %v; want the note pending", status, err)
	}

	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil || report.Embedded != 1 {
		t.Fatalf("SyncNotes() = %+v, %v; want the note re-embedded", report, err)
	}
	var old, current int
	if err := fixture.DB().QueryRow(
		`SELECT SUM(model_id = ?), SUM(model_id = ?) FROM rag_embeddings`, ai.EmbedModel, IndexModelKey,
	).Scan(&old, &current); err != nil {
		t.Fatalf("count embeddings: %v", err)
	}
	if old != 0 || current == 0 {
		t.Fatalf("rows under the old key = %d, under the index key = %d; want 0 and some", old, current)
	}
}
