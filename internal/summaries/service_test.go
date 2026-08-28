package summaries

import (
	"bytes"
	"context"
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

func newTestServices(t *testing.T) (*notes.Service, *Service, *fakeCompleter) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completer := &fakeCompleter{reply: "## Summary\n\nKey points about the note."}
	summaryService := NewService(provider, noteService, completer, nil)
	return noteService, summaryService, completer
}

func TestGeneratePersistsMarkdownAndSourceHash(t *testing.T) {
	noteService, summaryService, completer := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	got, err := summaryService.Generate(context.Background(), note.ID, "gemma3:4b")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if completer.calls != 1 {
		t.Fatalf("Completer.calls = %d, want 1", completer.calls)
	}
	if completer.lastDoc != note.BodyMarkdown {
		t.Fatalf("Completer document = %q, want %q", completer.lastDoc, note.BodyMarkdown)
	}
	if got.Markdown != completer.reply {
		t.Fatalf("Markdown = %q, want %q", got.Markdown, completer.reply)
	}
	if got.SourceHash != note.ContentHash {
		t.Fatalf("SourceHash = %q, want %q", got.SourceHash, note.ContentHash)
	}
	if got.Stale {
		t.Fatal("Stale = true, want false after generate")
	}
}

func TestGetAfterGenerateDoesNotCallCompleter(t *testing.T) {
	noteService, summaryService, completer := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := summaryService.Generate(context.Background(), note.ID, "gemma3:4b"); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	completer.calls = 0

	got, err := summaryService.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if completer.calls != 0 {
		t.Fatalf("Completer.calls = %d, want 0", completer.calls)
	}
	if got.Markdown == "" {
		t.Fatal("Markdown = empty, want cached summary")
	}
	if got.Stale {
		t.Fatal("Stale = true, want false for unchanged note")
	}
}

func TestGetAfterNoteBodyChangeReturnsStale(t *testing.T) {
	noteService, summaryService, completer := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := summaryService.Generate(context.Background(), note.ID, "gemma3:4b"); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	completer.calls = 0

	updated, err := noteService.UpdateWithHash(notes.SaveRequest{
		ID:                  note.ID,
		Title:               note.Title,
		BodyMarkdown:        "Chloroplasts capture light energy.",
		ExpectedContentHash: note.ContentHash,
	})
	if err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}

	got, err := summaryService.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if completer.calls != 0 {
		t.Fatalf("Completer.calls = %d, want 0", completer.calls)
	}
	if !got.Stale {
		t.Fatal("Stale = false, want true after note body change")
	}
	if got.SourceHash == updated.Note.ContentHash {
		t.Fatalf("SourceHash = %q, should still reflect pre-edit cache", got.SourceHash)
	}
}

func TestUpdateChangesMarkdownWithoutCompleter(t *testing.T) {
	noteService, summaryService, completer := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	generated, err := summaryService.Generate(context.Background(), note.ID, "gemma3:4b")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	completer.calls = 0

	const edited = "## Hand-edited summary"
	got, err := summaryService.Update(note.ID, edited)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if completer.calls != 0 {
		t.Fatalf("Completer.calls = %d, want 0", completer.calls)
	}
	if got.Markdown != edited {
		t.Fatalf("Markdown = %q, want %q", got.Markdown, edited)
	}
	if got.SourceHash != generated.SourceHash {
		t.Fatalf("SourceHash = %q, want unchanged %q", got.SourceHash, generated.SourceHash)
	}
}

func TestGenerateRejectsUnknownModel(t *testing.T) {
	noteService, summaryService, completer := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	_, err = summaryService.Generate(context.Background(), note.ID, "phi3:mini")
	if !errors.Is(err, ai.ErrUnknownModel) {
		t.Fatalf("Generate() error = %v, want %v", err, ai.ErrUnknownModel)
	}
	if completer.calls != 0 {
		t.Fatalf("Completer.calls = %d, want 0", completer.calls)
	}
}

func TestSummaries_logsOmitDocumentAndResponse(t *testing.T) {
	const plantedDocument = "SECRET_NOTE_BODY_ATP_synthesis_xyz"
	const plantedResponse = "SECRET_ASSISTANT_reply_summarize_this"

	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completer := &fakeCompleter{reply: plantedResponse}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	summaryService := NewService(provider, noteService, completer, logger)

	note, err := noteService.Create("Cells", plantedDocument)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := summaryService.Generate(context.Background(), note.ID, "gemma3:4b"); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	out := buf.String()
	for _, banned := range []string{plantedDocument, plantedResponse} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if !strings.Contains(out, "gemma3:4b") {
		t.Fatalf("log should include model id for observability: %s", out)
	}
}
