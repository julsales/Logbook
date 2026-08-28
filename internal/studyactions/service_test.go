package studyactions

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"logbook/internal/ai"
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

type fakeCompleter struct {
	calls   int
	reply   string
	lastDoc string
}

func (f *fakeCompleter) Complete(ctx context.Context, modelID, document string) (string, error) {
	f.calls++
	f.lastDoc = document
	return f.reply, nil
}

func newTestServices(t *testing.T) (*notes.Service, *Service, *fakeCompleter, *dbtest.WorkspaceFixture) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completer := &fakeCompleter{reply: "## Study action output"}
	service := NewService(provider, noteService, completer, nil)
	return noteService, service, completer, fixture
}

func TestSummarizeSelection_sendsOnlySelectionToCompleter(t *testing.T) {
	noteService, service, completer, _ := newTestServices(t)

	const uniqueNoteToken = "UNIQUE_NOTE_BODY_TOKEN_xyz789"
	const selection = "Mitochondria produce ATP."

	note, err := noteService.Create("Cells", uniqueNoteToken+"\n\n"+selection)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	got, err := service.SummarizeSelection(context.Background(), note.ID, "gemma3:4b", selection)
	if err != nil {
		t.Fatalf("SummarizeSelection() error = %v", err)
	}
	if completer.calls != 1 {
		t.Fatalf("Completer.calls = %d, want 1", completer.calls)
	}
	if completer.lastDoc != selection {
		t.Fatalf("Completer document = %q, want %q", completer.lastDoc, selection)
	}
	if strings.Contains(completer.lastDoc, uniqueNoteToken) {
		t.Fatalf("Completer document leaked note body token %q", uniqueNoteToken)
	}
	if got.Kind != KindSelectionSummary {
		t.Fatalf("Kind = %q, want %q", got.Kind, KindSelectionSummary)
	}
	if got.Markdown != completer.reply {
		t.Fatalf("Markdown = %q, want %q", got.Markdown, completer.reply)
	}
	if got.SourceHash != note.ContentHash {
		t.Fatalf("SourceHash = %q, want %q", got.SourceHash, note.ContentHash)
	}
}

func TestExplainSelection_sendsOnlySelectionToCompleter(t *testing.T) {
	noteService, service, completer, _ := newTestServices(t)

	const uniqueNoteToken = "UNIQUE_NOTE_BODY_TOKEN_abc456"
	const selection = "Chloroplasts capture light."

	note, err := noteService.Create("Plants", uniqueNoteToken+"\n\n"+selection)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	got, err := service.ExplainSelection(context.Background(), note.ID, "gemma3:4b", selection)
	if err != nil {
		t.Fatalf("ExplainSelection() error = %v", err)
	}
	if completer.calls != 1 {
		t.Fatalf("Completer.calls = %d, want 1", completer.calls)
	}
	if completer.lastDoc != selection {
		t.Fatalf("Completer document = %q, want %q", completer.lastDoc, selection)
	}
	if strings.Contains(completer.lastDoc, uniqueNoteToken) {
		t.Fatalf("Completer document leaked note body token %q", uniqueNoteToken)
	}
	if got.Kind != KindExplain {
		t.Fatalf("Kind = %q, want %q", got.Kind, KindExplain)
	}
}

func TestSummarizeSelection_rejectsEmptySelection(t *testing.T) {
	noteService, service, completer, _ := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	for _, selection := range []string{"", "   ", "\t\n"} {
		_, err = service.SummarizeSelection(context.Background(), note.ID, "gemma3:4b", selection)
		if !errors.Is(err, ErrEmptySelection) {
			t.Fatalf("SummarizeSelection(%q) error = %v, want %v", selection, err, ErrEmptySelection)
		}
	}
	if completer.calls != 0 {
		t.Fatalf("Completer.calls = %d, want 0", completer.calls)
	}
}

func TestExplainSelection_rejectsEmptySelection(t *testing.T) {
	noteService, service, completer, _ := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	_, err = service.ExplainSelection(context.Background(), note.ID, "gemma3:4b", "  ")
	if !errors.Is(err, ErrEmptySelection) {
		t.Fatalf("ExplainSelection() error = %v, want %v", err, ErrEmptySelection)
	}
	if completer.calls != 0 {
		t.Fatalf("Completer.calls = %d, want 0", completer.calls)
	}
}

func TestDraftFlashcards_persistsArtifactWithoutFlashcardRows(t *testing.T) {
	noteService, service, completer, fixture := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.\nRibosomes make proteins.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	const input = "Mitochondria produce ATP."
	got, err := service.DraftFlashcards(context.Background(), note.ID, "gemma3:4b", input)
	if err != nil {
		t.Fatalf("DraftFlashcards() error = %v", err)
	}
	if completer.calls != 1 {
		t.Fatalf("Completer.calls = %d, want 1", completer.calls)
	}
	if completer.lastDoc != input {
		t.Fatalf("Completer document = %q, want %q", completer.lastDoc, input)
	}
	if got.Kind != KindFlashcardDraft {
		t.Fatalf("Kind = %q, want %q", got.Kind, KindFlashcardDraft)
	}
	if got.Markdown != completer.reply {
		t.Fatalf("Markdown = %q, want %q", got.Markdown, completer.reply)
	}

	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM flashcards`).Scan(&count); err != nil {
		t.Fatalf("count flashcards: %v", err)
	}
	if count != 0 {
		t.Fatalf("flashcards count = %d, want 0", count)
	}
}

func TestStudyActions_rejectUnknownModel(t *testing.T) {
	noteService, service, completer, _ := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	selection := "Mitochondria produce ATP."
	ctx := context.Background()

	_, err = service.SummarizeSelection(ctx, note.ID, "phi3:mini", selection)
	if !errors.Is(err, ai.ErrUnknownModel) {
		t.Fatalf("SummarizeSelection() error = %v, want %v", err, ai.ErrUnknownModel)
	}
	_, err = service.ExplainSelection(ctx, note.ID, "phi3:mini", selection)
	if !errors.Is(err, ai.ErrUnknownModel) {
		t.Fatalf("ExplainSelection() error = %v, want %v", err, ai.ErrUnknownModel)
	}
	_, err = service.DraftFlashcards(ctx, note.ID, "phi3:mini", selection)
	if !errors.Is(err, ai.ErrUnknownModel) {
		t.Fatalf("DraftFlashcards() error = %v, want %v", err, ai.ErrUnknownModel)
	}
	if completer.calls != 0 {
		t.Fatalf("Completer.calls = %d, want 0", completer.calls)
	}
}

func TestStudyActions_logsOmitSelectionAndResponse(t *testing.T) {
	const plantedSelection = "SECRET_SELECTION_mito_atp_xyz"
	const plantedResponse = "SECRET_ASSISTANT_reply_explain_this"

	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completer := &fakeCompleter{reply: plantedResponse}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(provider, noteService, completer, logger)

	note, err := noteService.Create("Cells", "Unrelated note body content.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := service.SummarizeSelection(context.Background(), note.ID, "gemma3:4b", plantedSelection); err != nil {
		t.Fatalf("SummarizeSelection() error = %v", err)
	}

	out := buf.String()
	for _, banned := range []string{plantedSelection, plantedResponse, note.BodyMarkdown} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if !strings.Contains(out, "gemma3:4b") {
		t.Fatalf("log should include model id for observability: %s", out)
	}
}

func countArtifacts(t *testing.T, db *sql.DB, noteID int64, kind string) int {
	t.Helper()
	var count int
	err := db.QueryRow(
		`SELECT COUNT(*) FROM ai_study_artifacts WHERE note_id = ? AND kind = ?`,
		noteID, kind,
	).Scan(&count)
	if err != nil {
		t.Fatalf("count artifacts: %v", err)
	}
	return count
}

func TestSummarizeSelection_persistsArtifactRow(t *testing.T) {
	noteService, service, _, fixture := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	if _, err := service.SummarizeSelection(context.Background(), note.ID, "gemma3:4b", "Mitochondria produce ATP."); err != nil {
		t.Fatalf("SummarizeSelection() error = %v", err)
	}
	if count := countArtifacts(t, fixture.DB(), note.ID, KindSelectionSummary); count != 1 {
		t.Fatalf("artifact count = %d, want 1", count)
	}
}
