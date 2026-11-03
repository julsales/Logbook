package chat

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/review"
	"logbook/internal/studyactions"
	"logbook/internal/summaries"
	"logbook/internal/testing/dbtest"
)

const plantedPrepromptToken = "PLANTED_PREPROMPT_TOKEN_xyz"

type callRecorder struct {
	summaryDocs         []string
	summaryInstructions []string
	chatInstructions    []string
	chatDocs            []string
	studyDocs           []string
	studyInstructions   []string
}

type chatCompleter struct {
	rec   *callRecorder
	reply string
}

func (c *chatCompleter) Complete(ctx context.Context, modelID, instructions, document string) (string, error) {
	c.rec.chatInstructions = append(c.rec.chatInstructions, instructions)
	c.rec.chatDocs = append(c.rec.chatDocs, document)
	return c.reply, nil
}

type summaryCompleter struct {
	rec   *callRecorder
	reply string
}

func (c *summaryCompleter) Complete(ctx context.Context, modelID, instructions, document string) (string, error) {
	c.rec.summaryInstructions = append(c.rec.summaryInstructions, instructions)
	c.rec.summaryDocs = append(c.rec.summaryDocs, document)
	return c.reply, nil
}

type studyCompleter struct {
	rec   *callRecorder
	reply string
	err   error
}

func (c *studyCompleter) Complete(ctx context.Context, modelID, instructions, document string) (string, error) {
	c.rec.studyInstructions = append(c.rec.studyInstructions, instructions)
	c.rec.studyDocs = append(c.rec.studyDocs, document)
	if c.err != nil {
		return "", c.err
	}
	return c.reply, nil
}

func newPrepromptTestFixture(t *testing.T) (*notes.Service, *Service, *callRecorder, *dbtest.WorkspaceFixture) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	rec := &callRecorder{}
	chatSvc := NewService(provider, noteService, &chatCompleter{rec: rec, reply: "reply"}, nil)
	return noteService, chatSvc, rec, fixture
}

func TestSetPreprompt_thenSend_putsPrepromptInInstructionsNotDocument(t *testing.T) {
	noteService, service, rec, _ := newPrepromptTestFixture(t)

	const noteBody = "Mitochondria produce ATP in cells."
	const userMessage = "What do mitochondria do?"

	note, err := noteService.Create("Cells", noteBody)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	if err := service.SetPreprompt(plantedPrepromptToken); err != nil {
		t.Fatalf("SetPreprompt() error = %v", err)
	}

	if _, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, userMessage, ""); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if len(rec.chatInstructions) != 1 {
		t.Fatalf("chat instructions calls = %d, want 1", len(rec.chatInstructions))
	}
	instructions := rec.chatInstructions[0]
	if !strings.Contains(instructions, plantedPrepromptToken) {
		t.Fatalf("instructions must contain preprompt: %q", instructions)
	}
	if !strings.Contains(instructions, stylePrefixAsk) {
		t.Fatalf("instructions must contain style prefix: %q", instructions)
	}
	if !strings.Contains(instructions, userMessage) {
		t.Fatalf("instructions must contain user message: %q", instructions)
	}
	if len(rec.chatDocs) != 1 {
		t.Fatalf("chat document calls = %d, want 1", len(rec.chatDocs))
	}
	if rec.chatDocs[0] != noteBody {
		t.Fatalf("document = %q, want %q", rec.chatDocs[0], noteBody)
	}
	if strings.Contains(rec.chatDocs[0], plantedPrepromptToken) {
		t.Fatalf("document must not contain preprompt: %q", rec.chatDocs[0])
	}
}

func TestSetPreprompt_doesNotAffectSummaryGenerate(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	rec := &callRecorder{}

	chatSvc := NewService(provider, noteService, &chatCompleter{rec: rec, reply: "chat reply"}, nil)
	summarySvc := summaries.NewService(provider, noteService, &summaryCompleter{rec: rec, reply: "## Summary"}, nil)

	const noteBody = "Mitochondria produce ATP."
	note, err := noteService.Create("Cells", noteBody)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	if err := chatSvc.SetPreprompt(plantedPrepromptToken); err != nil {
		t.Fatalf("SetPreprompt() error = %v", err)
	}

	if _, err := summarySvc.Generate(context.Background(), note.ID, "gemma3:4b"); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if len(rec.summaryDocs) != 1 {
		t.Fatalf("summary document calls = %d, want 1", len(rec.summaryDocs))
	}
	if rec.summaryDocs[0] != noteBody {
		t.Fatalf("summary document = %q, want %q", rec.summaryDocs[0], noteBody)
	}
	if strings.Contains(rec.summaryDocs[0], plantedPrepromptToken) {
		t.Fatalf("summary document must not contain preprompt: %q", rec.summaryDocs[0])
	}
	if len(rec.summaryInstructions) != 1 {
		t.Fatalf("summary instruction calls = %d, want 1", len(rec.summaryInstructions))
	}
	if strings.TrimSpace(rec.summaryInstructions[0]) == "" {
		t.Fatal("summary instructions must not be empty")
	}
	if strings.Contains(rec.summaryInstructions[0], plantedPrepromptToken) {
		t.Fatalf("summary instructions must not contain preprompt: %q", rec.summaryInstructions[0])
	}
}

func TestSetPreprompt_doesNotAffectStudyactionsSelection(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	rec := &callRecorder{}

	chatSvc := NewService(provider, noteService, &chatCompleter{rec: rec, reply: "chat reply"}, nil)
	studySvc := studyactions.NewService(provider, noteService, &studyCompleter{rec: rec, reply: "selection summary"}, nil)

	const selection = "Selected mitochondria text."
	note, err := noteService.Create("Cells", "Full note body unrelated to selection.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	if err := chatSvc.SetPreprompt(plantedPrepromptToken); err != nil {
		t.Fatalf("SetPreprompt() error = %v", err)
	}

	if _, err := studySvc.SummarizeSelection(context.Background(), note.ID, "gemma3:4b", selection); err != nil {
		t.Fatalf("SummarizeSelection() error = %v", err)
	}
	if len(rec.studyDocs) != 1 {
		t.Fatalf("study document calls = %d, want 1", len(rec.studyDocs))
	}
	if rec.studyDocs[0] != selection {
		t.Fatalf("study document = %q, want %q", rec.studyDocs[0], selection)
	}
	if strings.Contains(rec.studyDocs[0], plantedPrepromptToken) {
		t.Fatalf("study document must not contain preprompt: %q", rec.studyDocs[0])
	}
	if len(rec.studyInstructions) != 1 {
		t.Fatalf("study instruction calls = %d, want 1", len(rec.studyInstructions))
	}
	if strings.TrimSpace(rec.studyInstructions[0]) == "" {
		t.Fatal("study instructions must not be empty")
	}
	if strings.Contains(rec.studyInstructions[0], plantedPrepromptToken) {
		t.Fatalf("study instructions must not contain preprompt: %q", rec.studyInstructions[0])
	}
}

func TestEmptyPreprompt_isNoOp(t *testing.T) {
	noteService, service, rec, _ := newPrepromptTestFixture(t)

	const noteBody = "Body text."
	const userMessage = "Hello?"

	note, err := noteService.Create("Cells", noteBody)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	wantInstructions := stylePrefixAsk + "\n\n" + userMessage

	if _, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, userMessage, ""); err != nil {
		t.Fatalf("Send() without SetPreprompt error = %v", err)
	}
	if rec.chatInstructions[0] != wantInstructions {
		t.Fatalf("unset preprompt instructions = %q, want %q", rec.chatInstructions[0], wantInstructions)
	}

	got, err := service.GetPreprompt()
	if err != nil {
		t.Fatalf("GetPreprompt() error = %v", err)
	}
	if got != "" {
		t.Fatalf("GetPreprompt() = %q, want empty", got)
	}

	rec.chatInstructions = nil
	if err := service.SetPreprompt(""); err != nil {
		t.Fatalf("SetPreprompt(\"\") error = %v", err)
	}
	if _, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, userMessage, ""); err != nil {
		t.Fatalf("Send() after empty SetPreprompt error = %v", err)
	}
	if rec.chatInstructions[0] != wantInstructions {
		t.Fatalf("empty preprompt instructions = %q, want %q", rec.chatInstructions[0], wantInstructions)
	}
	if strings.Contains(rec.chatInstructions[0], plantedPrepromptToken) {
		t.Fatalf("instructions must not contain preprompt token: %q", rec.chatInstructions[0])
	}
}

func TestPreprompt_logsOmitPrepromptAndNoteBody(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	rec := &callRecorder{}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(provider, noteService, &chatCompleter{rec: rec, reply: "assistant reply"}, logger)

	const plantedNoteToken = "SECRET_NOTE_BODY_preprompt_abc"
	const plantedUserMessage = "SECRET_USER_MESSAGE_preprompt_xyz"

	note, err := noteService.Create("Cells", plantedNoteToken)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if err := service.SetPreprompt(plantedPrepromptToken); err != nil {
		t.Fatalf("SetPreprompt() error = %v", err)
	}
	if _, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, plantedUserMessage, ""); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	out := buf.String()
	for _, banned := range []string{plantedPrepromptToken, plantedNoteToken, plantedUserMessage} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if !strings.Contains(out, "gemma3:4b") {
		t.Fatalf("log should include model id: %s", out)
	}
}

func TestGetSetPreprompt_roundTrip(t *testing.T) {
	_, service, _, _ := newPrepromptTestFixture(t)

	const text = "Always cite the note section."
	if err := service.SetPreprompt(text); err != nil {
		t.Fatalf("SetPreprompt() error = %v", err)
	}
	got, err := service.GetPreprompt()
	if err != nil {
		t.Fatalf("GetPreprompt() error = %v", err)
	}
	if got != text {
		t.Fatalf("GetPreprompt() = %q, want %q", got, text)
	}
}

func TestSetPreprompt_quizStartStillWorks(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	rec := &callRecorder{}
	chatSvc := NewService(provider, noteService, &chatCompleter{rec: rec, reply: "reply"}, nil)
	reviewSvc := review.NewService(provider)
	flashcardSvc := flashcards.NewService(provider, reviewSvc)
	quizSvc := quizzes.NewService(provider)

	note, err := noteService.Create("Quiz", "## Body\nA short section.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := flashcardSvc.Create(note.ID, "Q?", "A"); err != nil {
		t.Fatalf("Create() flashcard error = %v", err)
	}
	if err := chatSvc.SetPreprompt(plantedPrepromptToken); err != nil {
		t.Fatalf("SetPreprompt() error = %v", err)
	}

	started, err := quizSvc.Start(note.ID)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if len(started.Questions) != 1 {
		t.Fatalf("questions = %+v", started.Questions)
	}
}
