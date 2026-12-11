package generalchat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/chatmemory"
	"logbook/internal/ml/socratic"
	"logbook/internal/rag"
)

var errSummaryDown = errors.New("summary model down")

// compactingCompleter answers summary calls and reply calls separately.
type compactingCompleter struct {
	reply         string
	summary       string
	summaryErr    error
	summaries     []ai.Conversation
	summaryModels []string
	lastReply     ai.Conversation
	replies       int
}

func (c *compactingCompleter) Converse(_ context.Context, modelID string, conv ai.Conversation, onDelta func(string)) (string, error) {
	if conv.System == chatmemory.SummarizerSystem {
		c.summaries = append(c.summaries, conv)
		c.summaryModels = append(c.summaryModels, modelID)
		if onDelta != nil {
			return "", errors.New("summary calls must not stream into the reply")
		}
		return c.summary, c.summaryErr
	}
	c.replies++
	c.lastReply = conv
	return c.reply, nil
}

func sendAll(t *testing.T, service *Service, from, to int) {
	t.Helper()
	for i := from; i <= to; i++ {
		if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, fmt.Sprintf("m%d", i)); err != nil {
			t.Fatalf("Send(m%d) error = %v", i, err)
		}
	}
}

func TestSend_compactsOlderMessagesIntoASummaryPastTheTrigger(t *testing.T) {
	completer := &compactingCompleter{reply: "ok", summary: "- A usuária se chama Ju."}
	service, _, fixture := newTestService(t, &fakeRetriever{}, completer, nil)

	sendAll(t, service, 1, 11)
	if len(completer.summaries) != 0 {
		t.Fatalf("summary calls = %d before the trigger, want 0", len(completer.summaries))
	}

	sendAll(t, service, 12, 12) // 22 earlier messages: past compactAfterMessages
	if len(completer.summaries) != 1 {
		t.Fatalf("summary calls = %d, want 1", len(completer.summaries))
	}
	doc := completer.summaries[0].Document
	if !strings.Contains(doc, "Student: m1\n") || !strings.Contains(doc, "Student: m7\n") {
		t.Fatalf("summary input misses the older messages: %q", doc)
	}
	if strings.Contains(doc, "Student: m8\n") {
		t.Fatalf("summary input must leave the newest %d messages verbatim: %q", chatmemory.KeepVerbatimMessages, doc)
	}

	reply := completer.lastReply
	if reply.Summary != "- A usuária se chama Ju." {
		t.Fatalf("reply summary = %q", reply.Summary)
	}
	if len(reply.History) != chatmemory.KeepVerbatimMessages || reply.History[0].Content != "m8" {
		t.Fatalf("reply history = %+v, want the %d messages after the summary", reply.History, chatmemory.KeepVerbatimMessages)
	}

	var stored string
	if err := fixture.DB().QueryRow(`SELECT summary FROM general_chat_threads ORDER BY id DESC LIMIT 1`).Scan(&stored); err != nil {
		t.Fatalf("read summary: %v", err)
	}
	if stored != "- A usuária se chama Ju." {
		t.Fatalf("stored summary = %q", stored)
	}
	messages, err := service.ListMessages()
	if err != nil || len(messages) != 24 {
		t.Fatalf("ListMessages() = %d messages, %v; compaction must keep the transcript", len(messages), err)
	}
}

func TestSend_updatesTheSummaryIncrementally(t *testing.T) {
	completer := &compactingCompleter{reply: "ok", summary: "- primeiro resumo"}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)

	sendAll(t, service, 1, 12)
	completer.summary = "- segundo resumo"
	// After the first summary 8 messages stay verbatim; 7 more exchanges pass
	// the trigger again.
	sendAll(t, service, 13, 19)

	if len(completer.summaries) != 2 {
		t.Fatalf("summary calls = %d, want 2", len(completer.summaries))
	}
	second := completer.summaries[1].Document
	if !strings.Contains(second, "Current summary:\n- primeiro resumo") {
		t.Fatalf("second summary must start from the first: %q", second)
	}
	if strings.Contains(second, "Student: m1\n") {
		t.Fatalf("second summary must not re-read messages already summarized: %q", second)
	}
	if completer.lastReply.Summary != "- segundo resumo" {
		t.Fatalf("reply summary = %q, want the updated one", completer.lastReply.Summary)
	}
}

func TestSend_keepsThePreviousSummaryWhenTheSummaryCallFails(t *testing.T) {
	completer := &compactingCompleter{reply: "ok", summaryErr: errSummaryDown}
	service, _, fixture := newTestService(t, &fakeRetriever{}, completer, nil)

	sendAll(t, service, 1, 12)

	if completer.replies != 12 {
		t.Fatalf("replies = %d, want every send answered", completer.replies)
	}
	if completer.lastReply.Summary != "" {
		t.Fatalf("reply summary = %q, want none", completer.lastReply.Summary)
	}
	var through int64
	if err := fixture.DB().QueryRow(`SELECT summary_through_message_id FROM general_chat_threads ORDER BY id DESC LIMIT 1`).Scan(&through); err != nil {
		t.Fatalf("read summary: %v", err)
	}
	if through != 0 {
		t.Fatalf("summary_through_message_id = %d, want 0 after a failed summary", through)
	}
}

func TestNewConversation_startsWithoutTheOldSummary(t *testing.T) {
	completer := &compactingCompleter{reply: "ok", summary: "- resumo antigo"}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)

	sendAll(t, service, 1, 12)
	if err := service.NewConversation(); err != nil {
		t.Fatalf("NewConversation() error = %v", err)
	}
	sendAll(t, service, 13, 13)

	if completer.lastReply.Summary != "" || len(completer.lastReply.History) != 0 {
		t.Fatalf("new chat got summary %q and %d history messages, want none", completer.lastReply.Summary, len(completer.lastReply.History))
	}
}

func TestSend_largerContextWindowKeepsMoreHistoryBeforeCompacting(t *testing.T) {
	completer := &compactingCompleter{reply: "ok", summary: "- resumo"}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	var asked string
	service.SetContextWindow(func(modelID string) int { asked = modelID; return 16384 })

	sendAll(t, service, 1, 21) // 40 earlier messages at the last send: the 16k limit
	if len(completer.summaries) != 0 {
		t.Fatalf("summary calls = %d at the 16k limit, want 0", len(completer.summaries))
	}
	if len(completer.lastReply.History) != 40 || asked != "llama3.2:3b" {
		t.Fatalf("history = %d messages (window asked for %q), want 40", len(completer.lastReply.History), asked)
	}

	sendAll(t, service, 22, 22)
	if len(completer.summaries) != 1 || len(completer.lastReply.History) != 16 {
		t.Fatalf("summary calls = %d, history = %d; want 1 and the newest 16", len(completer.summaries), len(completer.lastReply.History))
	}
}

// Notes are rebuilt for each send and never stored as history, so a send that
// retrieves the most notes it can does not compact the chat.
func TestSend_largeRetrievedNotesDoNotTriggerCompaction(t *testing.T) {
	var hits []rag.Hit
	for i := 0; i < rag.DefaultRetrieveLimit; i++ {
		hits = append(hits, rag.Hit{SourceKind: rag.SourceKindNote, SourceID: int64(i + 1), Title: fmt.Sprintf("Nota %d", i), Text: strings.Repeat("n", rag.MaxChunkRunes), Score: 0.8})
	}
	completer := &compactingCompleter{reply: "ok", summary: "- resumo"}
	service, _, _ := newTestService(t, &fakeRetriever{hits: hits}, completer, nil)

	sendAll(t, service, 1, 11) // 20 earlier messages at the last send: the 8k limit
	if len(completer.summaries) != 0 {
		t.Fatalf("summary calls = %d with large notes, want 0", len(completer.summaries))
	}
	for _, turn := range completer.lastReply.History {
		if strings.Contains(turn.Content, "nnnn") {
			t.Fatalf("history carries note text: %+v", turn)
		}
	}
	if !strings.Contains(completer.lastReply.Document, strings.Repeat("n", rag.MaxChunkRunes)) {
		t.Fatalf("notes missing from the document channel")
	}
}

// After a summary, history sits at half its budget or less, so the next
// summary waits several exchanges even when every reply is long.
func TestSend_compactionLeavesRoomSoItDoesNotRunEveryTurn(t *testing.T) {
	completer := &compactingCompleter{reply: strings.Repeat("r", chatmemory.MessageRunes), summary: "- resumo"}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	limits := chatmemory.LimitsFor(ai.MinContextTokens)

	sent := 0
	for len(completer.summaries) == 0 {
		sent++
		sendAll(t, service, sent, sent)
		if sent > 20 {
			t.Fatalf("no summary after %d long exchanges", sent)
		}
	}
	total := 0
	for _, turn := range completer.lastReply.History {
		total += len([]rune(turn.Content))
	}
	if total > limits.Runes/2 || len(completer.lastReply.History)%2 != 0 {
		t.Fatalf("history after a summary = %d runes in %d messages, want at most %d in whole exchanges", total, len(completer.lastReply.History), limits.Runes/2)
	}

	first := sent
	for len(completer.summaries) == 1 {
		sent++
		sendAll(t, service, sent, sent)
	}
	if gap := sent - first; gap < 3 {
		t.Fatalf("second summary %d exchanges after the first, want at least 3", gap)
	}
}

func TestFitNotes_dropsLowestRankedNotesPastTheBudget(t *testing.T) {
	hits := []rag.Hit{
		{SourceID: 1, Title: "A", Text: strings.Repeat("a", 600)},
		{SourceID: 2, Title: "B", Text: strings.Repeat("b", 600)},
		{SourceID: 3, Title: "C", Text: strings.Repeat("c", 600)},
	}
	got := fitNotes(hits, 1000)
	if len(got) != 2 || got[0].Text != hits[0].Text || got[1].SourceID != 2 {
		t.Fatalf("fitNotes kept %+v, want A whole and B cut", got)
	}
	if size := len([]rune(buildDocument(got))); size > 1000 {
		t.Fatalf("document = %d runes, want at most 1000", size)
	}
	if all := fitNotes(hits, notesBudgetRunes); len(all) != 3 {
		t.Fatalf("fitNotes dropped notes under the budget: %d", len(all))
	}
}

func TestSend_compactionUsesConfiguredSummaryModelAndAppliesSocraticRepeatPenalty(t *testing.T) {
	if err := ai.AllowModel(socratic.ModelID); err != nil {
		t.Fatalf("AllowModel(socratic) = %v", err)
	}
	completer := &compactingCompleter{reply: "Pergunta?", summary: "- Tópico: fotossíntese."}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	service.SetSummaryModel(func(modelID string) string {
		if socratic.IsModel(modelID) {
			return "gemma3:4b"
		}
		return modelID
	})

	for i := 1; i <= 12; i++ {
		if _, err := service.Send(context.Background(), socratic.ModelID, ModeSocratic, fmt.Sprintf("m%d", i)); err != nil {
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

func TestSend_skipsCompactionWhenNoSummaryModelIsAvailable(t *testing.T) {
	if err := ai.AllowModel(socratic.ModelID); err != nil {
		t.Fatalf("AllowModel(socratic) = %v", err)
	}
	completer := &compactingCompleter{reply: "Pergunta?", summary: "poison"}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	service.SetSummaryModel(func(string) string { return "" })

	for i := 1; i <= 12; i++ {
		if _, err := service.Send(context.Background(), socratic.ModelID, ModeSocratic, fmt.Sprintf("m%d", i)); err != nil {
			t.Fatalf("Send(m%d) error = %v", i, err)
		}
	}
	if len(completer.summaries) != 0 {
		t.Fatalf("summaries = %d, want 0 when summary model is empty", len(completer.summaries))
	}
}
