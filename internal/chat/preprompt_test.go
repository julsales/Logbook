package chat

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"logbook/internal/ai"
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
	chatConvs           []ai.Conversation
	studyDocs           []string
	studyInstructions   []string
}

type chatCompleter struct {
	rec   *callRecorder
	reply string
}

func (c *chatCompleter) Converse(_ context.Context, _ string, conv ai.Conversation, _ func(string)) (string, error) {
	c.rec.chatConvs = append(c.rec.chatConvs, conv)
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
	if len(rec.chatConvs) != 1 {
		t.Fatalf("chat calls = %d, want 1", len(rec.chatConvs))
	}
	conv := rec.chatConvs[0]
	// The pre-prompt is user text: it goes in Preferences, below the trusted
	// rules, never in System or the note document.
	if conv.Preferences != plantedPrepromptToken {
		t.Fatalf("preferences = %q, want the preprompt", conv.Preferences)
	}
	if strings.Contains(conv.System, plantedPrepromptToken) || !strings.Contains(conv.System, stylePrefixAsk) {
		t.Fatalf("system = %q, want the style prefix without the preprompt", conv.System)
	}
	if conv.Message != userMessage {
		t.Fatalf("message = %q, want %q", conv.Message, userMessage)
	}
	if conv.Document != noteBody {
		t.Fatalf("document = %q, want %q", conv.Document, noteBody)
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

	wantSystem := stylePrefixAsk + "\n\n" + conversationRules

	if _, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, userMessage, ""); err != nil {
		t.Fatalf("Send() without SetPreprompt error = %v", err)
	}
	if conv := rec.chatConvs[0]; conv.System != wantSystem || conv.Preferences != "" || conv.Message != userMessage {
		t.Fatalf("unset preprompt conversation = %+v", conv)
	}

	got, err := service.GetPreprompt()
	if err != nil {
		t.Fatalf("GetPreprompt() error = %v", err)
	}
	if got != "" {
		t.Fatalf("GetPreprompt() = %q, want empty", got)
	}

	rec.chatConvs = nil
	if err := service.SetPreprompt(""); err != nil {
		t.Fatalf("SetPreprompt(\"\") error = %v", err)
	}
	if _, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, userMessage, ""); err != nil {
		t.Fatalf("Send() after empty SetPreprompt error = %v", err)
	}
	if conv := rec.chatConvs[0]; conv.System != wantSystem || conv.Preferences != "" || conv.Message != userMessage {
		t.Fatalf("empty preprompt conversation = %+v", conv)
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
