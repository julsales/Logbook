package summaries

import (
	"bytes"
	"context"
	"encoding/json"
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
	calls            int
	reply            string
	lastInstructions string
	lastDoc          string
	err              error
}

func (f *fakeCompleter) Complete(ctx context.Context, modelID, instructions, document string) (string, error) {
	f.calls++
	f.lastInstructions = instructions
	f.lastDoc = document
	if f.err != nil {
		return "", f.err
	}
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
	if completer.lastInstructions != summaryInstructions {
		t.Fatalf("Completer instructions = %q, want %q", completer.lastInstructions, summaryInstructions)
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

func TestSummaries_logsOmitCompleterErrorContent(t *testing.T) {
	const plantedDocument = "SECRET_NOTE_BODY_failure_xyz"
	const plantedPrompt = "SECRET_PROMPT_failure_xyz"
	const plantedResponse = "SECRET_RESPONSE_failure_xyz"

	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completerErr := errors.New("completer failed: " + plantedDocument + " " + plantedPrompt + " " + plantedResponse)
	completer := &fakeCompleter{err: completerErr}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	summaryService := NewService(provider, noteService, completer, logger)

	note, err := noteService.Create("Cells", plantedDocument)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	_, err = summaryService.Generate(context.Background(), note.ID, "gemma3:4b")
	if err == nil {
		t.Fatal("Generate() error = nil, want completer failure")
	}
	if !errors.Is(err, completerErr) {
		t.Fatalf("Generate() error = %v, want to preserve completer error", err)
	}
	if completer.calls != 1 {
		t.Fatalf("Completer.calls = %d, want 1", completer.calls)
	}
	if completer.lastDoc != note.BodyMarkdown {
		t.Fatalf("Completer document = %q, want %q", completer.lastDoc, note.BodyMarkdown)
	}

	cached, err := summaryService.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if cached.Markdown != "" {
		t.Fatalf("cached Markdown = %q, want empty after failed generation", cached.Markdown)
	}

	out := buf.String()
	for _, banned := range []string{plantedDocument, plantedPrompt, plantedResponse, completerErr.Error()} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}

	decoder := json.NewDecoder(strings.NewReader(out))
	var sawFailure bool
	for decoder.More() {
		var record struct {
			Level  string `json:"level"`
			Msg    string `json:"msg"`
			Model  string `json:"model"`
			NoteID int64  `json:"note_id"`
		}
		if err := decoder.Decode(&record); err != nil {
			t.Fatalf("decode log record: %v", err)
		}
		if record.Level == "ERROR" && record.Msg == "summary generation failed" {
			if record.Model != "gemma3:4b" || record.NoteID != note.ID {
				t.Fatalf("failure log context = model %q, note_id %d; want model %q, note_id %d", record.Model, record.NoteID, "gemma3:4b", note.ID)
			}
			sawFailure = true
		}
	}
	if !sawFailure {
		t.Fatalf("logs should retain a sanitized ERROR failure record: %s", out)
	}
	if strings.Contains(out, "summary generation finished") {
		t.Fatalf("logs should not report successful generation: %s", out)
	}
}

func TestDraftReturnsMarkdownWithoutSaving(t *testing.T) {
	noteService, summaryService, completer := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	draft, err := summaryService.Draft(context.Background(), note.ID, "gemma3:4b")
	if err != nil {
		t.Fatalf("Draft() error = %v", err)
	}
	if draft.Markdown != completer.reply || draft.SourceHash != note.ContentHash {
		t.Fatalf("Draft() = %+v, want the reply and the note hash", draft)
	}

	saved, err := summaryService.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if saved.Markdown != "" {
		t.Fatalf("Get() after Draft() = %q, want nothing saved", saved.Markdown)
	}
}

func TestDraftLeavesTheSavedSummaryAlone(t *testing.T) {
	noteService, summaryService, completer := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := summaryService.Save(note.ID, "My own words.", note.ContentHash); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	completer.reply = "A new draft."
	if _, err := summaryService.Draft(context.Background(), note.ID, "gemma3:4b"); err != nil {
		t.Fatalf("Draft() error = %v", err)
	}

	saved, err := summaryService.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if saved.Markdown != "My own words." {
		t.Fatalf("saved summary = %q, want it untouched by a draft", saved.Markdown)
	}
}

func TestSaveKeepsTheHashTheDraftWasWrittenFrom(t *testing.T) {
	noteService, summaryService, _ := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	draftHash := note.ContentHash
	if _, err := noteService.UpdateWithHash(notes.SaveRequest{
		ID:                  note.ID,
		Title:               note.Title,
		BodyMarkdown:        "Mitochondria and chloroplasts.",
		ExpectedContentHash: note.ContentHash,
	}); err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}

	saved, err := summaryService.Save(note.ID, "Written before the edit.", draftHash)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if !saved.Stale {
		t.Fatalf("Save() Stale = false, want true: the note changed after the draft")
	}

	fresh, err := summaryService.Save(note.ID, "Written now.", "")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if fresh.Stale || fresh.Markdown != "Written now." {
		t.Fatalf("Save() without a hash = %+v, want the current note hash", fresh)
	}
}

func TestSaveRejectsAnEmptySummary(t *testing.T) {
	noteService, summaryService, _ := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := summaryService.Save(note.ID, "  \n", ""); !errors.Is(err, ErrEmptySummary) {
		t.Fatalf("Save() error = %v, want ErrEmptySummary", err)
	}
}

func TestDeleteRemovesTheSavedSummary(t *testing.T) {
	noteService, summaryService, _ := newTestServices(t)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := summaryService.Save(note.ID, "Short.", ""); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if err := summaryService.Delete(note.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	saved, err := summaryService.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if saved.Markdown != "" {
		t.Fatalf("Get() after Delete() = %q, want none", saved.Markdown)
	}
	if err := summaryService.Delete(note.ID); err != nil {
		t.Fatalf("Delete() of a missing summary error = %v, want nil", err)
	}
}

func TestNoteKeepsMultipleSummariesIncludingSelection(t *testing.T) {
	noteService, summaryService, _ := newTestServices(t)

	note, err := noteService.Create("World War II", "Allies and Axis fought between 1939 and 1945.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	first, err := summaryService.Save(note.ID, "First whole-note summary.", note.ContentHash)
	if err != nil {
		t.Fatalf("Save(first) error = %v", err)
	}
	second, err := summaryService.Save(note.ID, "Second whole-note summary.", note.ContentHash)
	if err != nil {
		t.Fatalf("Save(second) error = %v", err)
	}
	selection, err := summaryService.SaveSelection(note.ID, "Selection summary of Allies.")
	if err != nil {
		t.Fatalf("SaveSelection() error = %v", err)
	}
	if first.ID == 0 || second.ID == 0 || selection.ID == 0 || first.ID == second.ID || second.ID == selection.ID {
		t.Fatalf("ids = %d, %d, %d, want distinct non-zero ids", first.ID, second.ID, selection.ID)
	}
	if first.Scope != ScopeNote || selection.Scope != ScopeSelection {
		t.Fatalf("scopes = %q, %q, want %q, %q", first.Scope, selection.Scope, ScopeNote, ScopeSelection)
	}

	all, err := summaryService.List(note.ID)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("len(List()) = %d, want 3: %+v", len(all), all)
	}

	updated, err := summaryService.UpdateByID(first.ID, "Edited first summary.")
	if err != nil {
		t.Fatalf("UpdateByID() error = %v", err)
	}
	if updated.ID != first.ID || updated.Markdown != "Edited first summary." || updated.Scope != ScopeNote {
		t.Fatalf("updated = %+v", updated)
	}

	if err := summaryService.DeleteByID(second.ID); err != nil {
		t.Fatalf("DeleteByID() error = %v", err)
	}
	remaining, err := summaryService.List(note.ID)
	if err != nil {
		t.Fatalf("List() after delete error = %v", err)
	}
	if len(remaining) != 2 {
		t.Fatalf("remaining = %+v, want 2 summaries left", remaining)
	}
}
