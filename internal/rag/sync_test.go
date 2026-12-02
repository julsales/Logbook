package rag

import (
	"context"
	"errors"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/notes"
)

type failingEmbedder struct{ err error }

func (e failingEmbedder) Embed(context.Context, string, []string) ([][]float32, error) {
	return nil, e.err
}

func TestSyncNotes_indexesAndEmbedsNewNotes(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder
	service.SetNotes(noteService)

	note, err := noteService.Create("Cells", "# Biology\n\nMitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if report.Indexed != 1 {
		t.Fatalf("Indexed = %d, want 1", report.Indexed)
	}
	if got := listNoteEmbeddings(t, fixture, note.ID); len(got) == 0 {
		t.Fatal("expected embeddings for the new note")
	}
}

func TestSyncNotes_skipsUnchangedNotes(t *testing.T) {
	service, noteService, _ := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder
	service.SetNotes(noteService)
	if _, err := noteService.Create("Cells", "Mitochondria produce ATP."); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("first SyncNotes() error = %v", err)
	}
	callsAfterFirst := embedder.calls

	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("second SyncNotes() error = %v", err)
	}
	if report.Indexed != 0 || report.Embedded != 0 || embedder.calls != callsAfterFirst {
		t.Fatalf("second sync did work: report=%+v calls=%d (was %d)", report, embedder.calls, callsAfterFirst)
	}
}

func TestSyncNotes_reindexesEditedNoteOnly(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder
	service.SetNotes(noteService)
	edited, err := noteService.Create("Cells", "Old text about mitochondria.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	other, err := noteService.Create("Atoms", "Protons and neutrons.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("first SyncNotes() error = %v", err)
	}
	otherBefore := listNoteEmbeddings(t, fixture, other.ID)

	if _, err := noteService.UpdateWithHash(saveRequest(edited, "New text about ribosomes.")); err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}
	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if report.Indexed != 1 {
		t.Fatalf("Indexed = %d, want 1 (only the edited note)", report.Indexed)
	}
	texts := listChunkTexts(t, fixture, edited.ID)
	if len(texts) != 1 || texts[0] != "New text about ribosomes." {
		t.Fatalf("chunks = %q, want the new text only", texts)
	}
	otherAfter := listNoteEmbeddings(t, fixture, other.ID)
	if len(otherAfter) != len(otherBefore) || otherAfter[0].chunkID != otherBefore[0].chunkID {
		t.Fatal("untouched note was re-chunked")
	}
}

func TestSyncNotes_removesChunksOfDeletedNotes(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	service.embedder = &recordingEmbedder{dims: 4}
	service.SetNotes(noteService)
	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if err := noteService.Delete(note.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if report.Removed != 1 {
		t.Fatalf("Removed = %d, want 1", report.Removed)
	}
	if got := listChunkTexts(t, fixture, note.ID); len(got) != 0 {
		t.Fatalf("stale chunks left behind: %q", got)
	}
}

func TestSyncNotes_keepsChunksWhenEmbedderFailsAndRetriesLater(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	service.SetNotes(noteService)
	service.embedder = failingEmbedder{err: errors.New("ollama down")}
	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	report, err := service.SyncNotes(context.Background(), nil)
	if err == nil {
		t.Fatal("SyncNotes() error = nil, want the embedder failure")
	}
	if report.Indexed != 1 || report.Pending != 1 {
		t.Fatalf("report = %+v, want Indexed=1 Pending=1", report)
	}
	if len(listChunkTexts(t, fixture, note.ID)) == 0 {
		t.Fatal("chunks must be kept so embedding can be retried")
	}

	service.embedder = &recordingEmbedder{dims: 4}
	report, err = service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("retry SyncNotes() error = %v", err)
	}
	if report.Indexed != 0 || report.Embedded != 1 || report.Pending != 0 {
		t.Fatalf("retry report = %+v, want only the embedding done", report)
	}
	if len(listNoteEmbeddings(t, fixture, note.ID)) == 0 {
		t.Fatal("expected embeddings after retry")
	}
}

func TestSyncNotes_reembedsWhenEmbeddingModelChanges(t *testing.T) {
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
	if _, err := fixture.DB().Exec(`UPDATE rag_embeddings SET model_id = 'older-embed-model'`); err != nil {
		t.Fatalf("simulate older model: %v", err)
	}

	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if report.Embedded != 1 {
		t.Fatalf("Embedded = %d, want 1", report.Embedded)
	}
	got := listNoteEmbeddings(t, fixture, note.ID)
	if len(got) == 0 || got[0].modelID != ai.EmbedModel {
		t.Fatalf("embeddings = %+v, want model %q", got, ai.EmbedModel)
	}
}

func TestSyncNotes_ignoresEmptyNotes(t *testing.T) {
	service, noteService, _ := newTestService(t)
	service.embedder = &recordingEmbedder{dims: 4}
	service.SetNotes(noteService)
	if _, err := noteService.Create("Blank", "   "); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if report.Embedded != 0 || report.Pending != 0 {
		t.Fatalf("report = %+v, want nothing to embed", report)
	}
}

func TestResetNoteIndex_forcesFullRebuild(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	service.embedder = &recordingEmbedder{dims: 4}
	service.SetNotes(noteService)
	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if err := service.ResetNoteIndex(); err != nil {
		t.Fatalf("ResetNoteIndex() error = %v", err)
	}
	if len(listChunkTexts(t, fixture, note.ID)) != 0 {
		t.Fatal("ResetNoteIndex() left chunks behind")
	}
	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if report.Indexed != 1 || report.Embedded != 1 {
		t.Fatalf("report = %+v, want a full rebuild", report)
	}
}

func saveRequest(note notes.Note, body string) notes.SaveRequest {
	return notes.SaveRequest{ID: note.ID, Title: note.Title, BodyMarkdown: body, ExpectedContentHash: note.ContentHash}
}

func TestSyncNotes_doesNotReindexUnchangedBlankNote(t *testing.T) {
	service, noteService, _ := newTestService(t)
	service.embedder = &recordingEmbedder{dims: 4}
	service.SetNotes(noteService)
	if _, err := noteService.Create("Empty", "  \n\t\n"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("first SyncNotes() error = %v", err)
	}

	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("second SyncNotes() error = %v", err)
	}
	if report.Indexed != 0 {
		t.Fatalf("Indexed = %d, want 0 for an unchanged blank note", report.Indexed)
	}
}

func TestSyncNotes_dropsChunksOfNoteThatBecomesBlank(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	service.embedder = &recordingEmbedder{dims: 4}
	service.SetNotes(noteService)
	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("first SyncNotes() error = %v", err)
	}
	if _, err := noteService.UpdateWithHash(saveRequest(note, "   ")); err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}

	if _, err := service.SyncNotes(context.Background(), nil); err != nil {
		t.Fatalf("SyncNotes() error = %v", err)
	}
	if texts := listChunkTexts(t, fixture, note.ID); len(texts) != 0 {
		t.Fatalf("chunks = %q, want none after the note became blank", texts)
	}
	report, err := service.SyncNotes(context.Background(), nil)
	if err != nil {
		t.Fatalf("third SyncNotes() error = %v", err)
	}
	if report.Indexed != 0 {
		t.Fatalf("Indexed = %d, want 0 once the blank note is up to date", report.Indexed)
	}
}
