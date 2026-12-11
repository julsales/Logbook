package chat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/chatmemory"
	"logbook/internal/ml/socratic"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

// memoryCompleter answers summary calls and reply calls separately.
type memoryCompleter struct {
	summary       string
	summaryErr    error
	summaries     []ai.Conversation
	summaryModels []string
	lastReply     ai.Conversation
}

func (c *memoryCompleter) Converse(_ context.Context, modelID string, conv ai.Conversation, onDelta func(string)) (string, error) {
	if conv.System == chatmemory.SummarizerSystem {
		c.summaries = append(c.summaries, conv)
		c.summaryModels = append(c.summaryModels, modelID)
		if onDelta != nil {
			return "", errors.New("summary calls must not stream into the reply")
		}
		return c.summary, c.summaryErr
	}
	c.lastReply = conv
	return "reply to " + conv.Message, nil
}

func newMemoryService(t *testing.T, completer Completer) (*notes.Service, *Service, *dbtest.WorkspaceFixture) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	return noteService, NewService(provider, noteService, completer, nil), fixture
}

func sendNote(t *testing.T, service *Service, noteID int64, from, to int) {
	t.Helper()
	for i := from; i <= to; i++ {
		if _, err := service.Send(context.Background(), noteID, "llama3.2:3b", ModeAsk, fmt.Sprintf("m%d", i), ""); err != nil {
			t.Fatalf("Send(m%d) error = %v", i, err)
		}
	}
}

func TestSend_carriesEarlierTurnsAsHistoryAndTheNoteFreshEachTime(t *testing.T) {
	completer := &memoryCompleter{}
	noteService, service, _ := newMemoryService(t, completer)
	const noteBody = "NOTE_BODY_token: mitochondria produce ATP."
	note, err := noteService.Create("Cells", noteBody)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	if _, err := service.Send(context.Background(), note.ID, "llama3.2:3b", ModeAsk, "Me chama de Ju.", ""); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if _, err := service.Send(context.Background(), note.ID, "llama3.2:3b", ModeAsk, "Qual é o meu nome?", ""); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	conv := completer.lastReply
	want := []ai.Turn{{Role: ai.RoleUser, Content: "Me chama de Ju."}, {Role: ai.RoleAssistant, Content: "reply to Me chama de Ju."}}
	if fmt.Sprint(conv.History) != fmt.Sprint(want) {
		t.Fatalf("history = %+v, want %+v", conv.History, want)
	}
	if conv.Message != "Qual é o meu nome?" {
		t.Fatalf("message = %q, want the latest message last", conv.Message)
	}
	if conv.Document != noteBody {
		t.Fatalf("document = %q, want the note", conv.Document)
	}
	for _, turn := range conv.History {
		if strings.Contains(turn.Content, "NOTE_BODY_token") {
			t.Fatalf("history carries note text: %+v", turn)
		}
	}
	if strings.Contains(conv.System, "Ju") {
		t.Fatalf("system must hold no user text: %q", conv.System)
	}
}

func TestSend_historyComesOnlyFromThisNotesThread(t *testing.T) {
	completer := &memoryCompleter{}
	noteService, service, _ := newMemoryService(t, completer)
	noteA, err := noteService.Create("A", "Note A.")
	if err != nil {
		t.Fatalf("Create() note A error = %v", err)
	}
	noteB, err := noteService.Create("B", "Note B.")
	if err != nil {
		t.Fatalf("Create() note B error = %v", err)
	}

	if _, err := service.Send(context.Background(), noteA.ID, "llama3.2:3b", ModeAsk, "NOTE_A_CHAT_secret", ""); err != nil {
		t.Fatalf("Send(A) error = %v", err)
	}
	if _, err := service.Send(context.Background(), noteB.ID, "llama3.2:3b", ModeAsk, "Hello B", ""); err != nil {
		t.Fatalf("Send(B) error = %v", err)
	}
	if len(completer.lastReply.History) != 0 {
		t.Fatalf("note B history = %+v, want none from note A", completer.lastReply.History)
	}
}

func TestSend_compactsLongNoteChatsIntoASummaryPerNote(t *testing.T) {
	completer := &memoryCompleter{summary: "- A usuária se chama Ju."}
	noteService, service, fixture := newMemoryService(t, completer)
	noteA, err := noteService.Create("A", "Note A.")
	if err != nil {
		t.Fatalf("Create() note A error = %v", err)
	}
	noteB, err := noteService.Create("B", "Note B.")
	if err != nil {
		t.Fatalf("Create() note B error = %v", err)
	}

	sendNote(t, service, noteA.ID, 1, 11)
	if len(completer.summaries) != 0 {
		t.Fatalf("summary calls = %d before the trigger, want 0", len(completer.summaries))
	}
	sendNote(t, service, noteA.ID, 12, 12) // 22 earlier messages: past the 8k limit
	if len(completer.summaries) != 1 {
		t.Fatalf("summary calls = %d, want 1", len(completer.summaries))
	}
	if doc := completer.summaries[0].Document; strings.Contains(doc, "Note A.") || !strings.Contains(doc, "Student: m1\n") {
		t.Fatalf("summary input = %q, want chat messages only", doc)
	}
	reply := completer.lastReply
	if reply.Summary != "- A usuária se chama Ju." || len(reply.History) != chatmemory.KeepVerbatimMessages || reply.History[0].Content != "m8" {
		t.Fatalf("reply summary = %q, history = %+v", reply.Summary, reply.History)
	}

	var stored string
	if err := fixture.DB().QueryRow(`SELECT summary FROM chat_threads WHERE note_id = ?`, noteA.ID).Scan(&stored); err != nil {
		t.Fatalf("read summary: %v", err)
	}
	if stored != reply.Summary {
		t.Fatalf("stored summary = %q", stored)
	}

	sendNote(t, service, noteB.ID, 1, 1)
	if completer.lastReply.Summary != "" || len(completer.lastReply.History) != 0 {
		t.Fatalf("note B got note A's memory: %+v", completer.lastReply)
	}
}

func TestSend_noteChatGoesOnWhenTheSummaryCallFails(t *testing.T) {
	completer := &memoryCompleter{summaryErr: errors.New("summary model down")}
	noteService, service, fixture := newMemoryService(t, completer)
	note, err := noteService.Create("A", "Note A.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	sendNote(t, service, note.ID, 1, 12)
	if len(completer.summaries) == 0 {
		t.Fatal("summary was never attempted")
	}
	limits := chatmemory.LimitsFor(ai.MinContextTokens)
	if got := completer.lastReply; got.Summary != "" || len(got.History) != limits.Messages || got.Message != "m12" {
		t.Fatalf("reply = summary %q, %d history messages, message %q", got.Summary, len(got.History), got.Message)
	}
	var through int64
	if err := fixture.DB().QueryRow(`SELECT summary_through_message_id FROM chat_threads WHERE note_id = ?`, note.ID).Scan(&through); err != nil {
		t.Fatalf("read summary: %v", err)
	}
	if through != 0 {
		t.Fatalf("summary_through_message_id = %d, want 0 after a failed summary", through)
	}
}

func TestSend_largerContextWindowKeepsMoreNoteChatHistory(t *testing.T) {
	completer := &memoryCompleter{summary: "- resumo"}
	noteService, service, _ := newMemoryService(t, completer)
	var asked string
	service.SetContextWindow(func(modelID string) int { asked = modelID; return 16384 })
	note, err := noteService.Create("A", "Note A.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	sendNote(t, service, note.ID, 1, 21) // 40 earlier messages: the 16k limit
	if len(completer.summaries) != 0 || len(completer.lastReply.History) != 40 || asked != "llama3.2:3b" {
		t.Fatalf("summaries = %d, history = %d (window asked for %q); want 0 and 40", len(completer.summaries), len(completer.lastReply.History), asked)
	}
}

// The note is sent with every message and never stored, so a note as large as
// the selection logic allows does not set off compaction.
func TestSend_largeNoteDoesNotTriggerCompaction(t *testing.T) {
	completer := &memoryCompleter{summary: "- resumo"}
	noteService, service, _ := newMemoryService(t, completer)
	note, err := noteService.Create("Big", strings.Repeat("n", 20000))
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	sendNote(t, service, note.ID, 1, 11)
	if len(completer.summaries) != 0 {
		t.Fatalf("summary calls = %d with a large note, want 0", len(completer.summaries))
	}
}

func TestSend_noteChatCompactionUsesSummaryModelAndAppliesSocraticRepeatPenalty(t *testing.T) {
	if err := ai.AllowModel(socratic.ModelID); err != nil {
		t.Fatalf("AllowModel(socratic) = %v", err)
	}
	completer := &memoryCompleter{summary: "- Resumo da conversa."}
	noteService, service, _ := newMemoryService(t, completer)
	service.SetSummaryModel(func(modelID string) string {
		if socratic.IsModel(modelID) {
			return "gemma3:4b"
		}
		return modelID
	})
	note, err := noteService.Create("A", "Note A.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	for i := 1; i <= 12; i++ {
		if _, err := service.Send(context.Background(), note.ID, socratic.ModelID, ModeSocratic, fmt.Sprintf("m%d", i), ""); err != nil {
			t.Fatalf("Send(m%d) error = %v", i, err)
		}
	}
	if len(completer.summaryModels) != 1 || completer.summaryModels[0] != "gemma3:4b" {
		t.Fatalf("summary models = %v, want [gemma3:4b]", completer.summaryModels)
	}
	if completer.lastReply.RepeatPenalty != socratic.RepeatPenalty {
		t.Fatalf("RepeatPenalty = %v, want %v", completer.lastReply.RepeatPenalty, socratic.RepeatPenalty)
	}
}
