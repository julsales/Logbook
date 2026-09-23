package studyactions

import (
	"bytes"
	"context"
	"database/sql"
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
	if completer.lastInstructions != selectionSummaryInstructions {
		t.Fatalf("Completer instructions = %q, want %q", completer.lastInstructions, selectionSummaryInstructions)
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
	if completer.lastInstructions != selectionExplainInstructions {
		t.Fatalf("Completer instructions = %q, want %q", completer.lastInstructions, selectionExplainInstructions)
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
	if completer.lastInstructions != flashcardDraftInstructions {
		t.Fatalf("Completer instructions = %q, want %q", completer.lastInstructions, flashcardDraftInstructions)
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

func TestStudyActions_logsOmitCompleterErrorContent(t *testing.T) {
	const plantedBody = "SECRET_NOTE_BODY_study_action_xyz"
	const plantedSelection = "SECRET_SELECTION_study_action_xyz"
	const plantedPrompt = "SECRET_PROMPT_study_action_xyz"
	const plantedResponse = "SECRET_RESPONSE_study_action_xyz"

	tests := []struct {
		name     string
		action   string
		kind     string
		input    string
		run      func(context.Context, *Service, int64, string, string) (Artifact, error)
		expected string
	}{
		{
			name:     "summarize selection",
			action:   "selection summary",
			kind:     KindSelectionSummary,
			input:    plantedSelection,
			expected: plantedSelection,
			run: func(ctx context.Context, service *Service, noteID int64, modelID, input string) (Artifact, error) {
				return service.SummarizeSelection(ctx, noteID, modelID, input)
			},
		},
		{
			name:     "explain selection",
			action:   "selection explain",
			kind:     KindExplain,
			input:    plantedSelection,
			expected: plantedSelection,
			run: func(ctx context.Context, service *Service, noteID int64, modelID, input string) (Artifact, error) {
				return service.ExplainSelection(ctx, noteID, modelID, input)
			},
		},
		{
			name:     "draft flashcards",
			action:   "flashcard draft",
			kind:     KindFlashcardDraft,
			input:    plantedBody,
			expected: plantedBody,
			run: func(ctx context.Context, service *Service, noteID int64, modelID, input string) (Artifact, error) {
				return service.DraftFlashcards(ctx, noteID, modelID, input)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := dbtest.NewWorkspace(t)
			provider := staticWorkspaceProvider{workspace: fixture.Workspace}
			noteService := notes.NewService(provider)
			completerErr := errors.New("completer failed: " + plantedBody + " " + plantedSelection + " " + plantedPrompt + " " + plantedResponse)
			completer := &fakeCompleter{err: completerErr}

			var buf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buf, nil))
			service := NewService(provider, noteService, completer, logger)

			note, err := noteService.Create("Cells", plantedBody+"\n\n"+plantedSelection)
			if err != nil {
				t.Fatalf("Create() note error = %v", err)
			}
			_, err = tt.run(context.Background(), service, note.ID, "gemma3:4b", tt.input)
			if err == nil {
				t.Fatal("action error = nil, want completer failure")
			}
			if !errors.Is(err, completerErr) {
				t.Fatalf("action error = %v, want to preserve completer error", err)
			}
			if completer.calls != 1 {
				t.Fatalf("Completer.calls = %d, want 1", completer.calls)
			}
			if completer.lastDoc != tt.expected {
				t.Fatalf("Completer document = %q, want %q", completer.lastDoc, tt.expected)
			}
			if count := countArtifacts(t, fixture.DB(), note.ID, tt.kind); count != 0 {
				t.Fatalf("artifact count = %d, want 0 after failed action", count)
			}
			var flashcardCount int
			if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM flashcards`).Scan(&flashcardCount); err != nil {
				t.Fatalf("count flashcards: %v", err)
			}
			if flashcardCount != 0 {
				t.Fatalf("flashcards count = %d, want 0 after failed action", flashcardCount)
			}

			out := buf.String()
			for _, banned := range []string{plantedBody, plantedSelection, plantedPrompt, plantedResponse, completerErr.Error()} {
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
				if record.Level == "ERROR" && record.Msg == tt.action+" failed" {
					if record.Model != "gemma3:4b" || record.NoteID != note.ID {
						t.Fatalf("failure log context = model %q, note_id %d; want model %q, note_id %d", record.Model, record.NoteID, "gemma3:4b", note.ID)
					}
					sawFailure = true
				}
			}
			if !sawFailure {
				t.Fatalf("logs should retain a sanitized ERROR failure record: %s", out)
			}
			if strings.Contains(out, tt.action+" finished") {
				t.Fatalf("logs should not report successful action: %s", out)
			}
		})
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
