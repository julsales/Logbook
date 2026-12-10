package generalchat

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/chatmemory"
	"logbook/internal/rag"
)

func photosynthesisHits() []rag.Hit {
	return []rag.Hit{{SourceKind: rag.SourceKindNote, SourceID: 1, Title: "Fotossíntese", Text: "Fase clara produz ATP e NADPH.", Score: 0.9}}
}

func TestSend_carriesEarlierTurnsAsHistoryAndTheNewMessageLast(t *testing.T) {
	completer := &fakeCompleter{reply: "A fase clara produz ATP."}
	service, _, _ := newTestService(t, &fakeRetriever{hits: photosynthesisHits()}, completer, nil)

	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "O que a fase clara produz?"); err != nil {
		t.Fatalf("first Send() error = %v", err)
	}
	if len(completer.lastConversation.History) != 0 {
		t.Fatalf("first turn history = %+v, want none", completer.lastConversation.History)
	}

	completer.reply = "Oi! Quer revisar mais alguma coisa?"
	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "oi"); err != nil {
		t.Fatalf("second Send() error = %v", err)
	}
	conv := completer.lastConversation
	want := []ai.Turn{
		{Role: ai.RoleUser, Content: "O que a fase clara produz?"},
		{Role: ai.RoleAssistant, Content: "A fase clara produz ATP."},
	}
	if len(conv.History) != len(want) {
		t.Fatalf("history = %+v, want %+v", conv.History, want)
	}
	for i := range want {
		if conv.History[i] != want[i] {
			t.Fatalf("history[%d] = %+v, want %+v", i, conv.History[i], want[i])
		}
	}
	if conv.Message != "oi" {
		t.Fatalf("message = %q, want the new message on its own", conv.Message)
	}
	if strings.Contains(conv.System, "fase clara") || strings.Contains(conv.System, "ATP") {
		t.Fatalf("system text must not carry user text: %q", conv.System)
	}
	for _, want := range []string{"one ongoing conversation", "earlier replies", "greeting"} {
		if !strings.Contains(conv.System, want) {
			t.Fatalf("system text must contain %q: %q", want, conv.System)
		}
	}
	if strings.Contains(conv.System, "do not answer earlier questions") {
		t.Fatalf("system text must not tell the model to ignore earlier turns: %q", conv.System)
	}
	if conv.Instructions != "" {
		t.Fatalf("general chat must not send instructions in the user turn: %q", conv.Instructions)
	}
}

func TestSend_historyKeepsTheLatestMessagesUpToTheCount(t *testing.T) {
	completer := &fakeCompleter{reply: "ok"}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)

	// Eleven sends: the last one sees exactly the 20 earlier messages of the 8k window,
	// the most compaction allows before folding them into the summary.
	for i := 1; i <= 11; i++ {
		if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, fmt.Sprintf("m%d", i)); err != nil {
			t.Fatalf("Send(m%d) error = %v", i, err)
		}
	}
	history := completer.lastConversation.History
	if len(history) != chatmemory.LimitsFor(ai.MinContextTokens).Messages {
		t.Fatalf("history = %d messages, want %d", len(history), chatmemory.LimitsFor(ai.MinContextTokens).Messages)
	}
	if history[0].Content != "m1" || history[len(history)-2].Content != "m10" {
		t.Fatalf("history = %+v, want exchanges m1..m10 in order", history)
	}
	if completer.calls != 11 {
		t.Fatalf("completer calls = %d, want 11 replies and no summary yet", completer.calls)
	}
}

// When the summary call fails, history still stays within the budget.
func TestSend_historyStaysWithinTheCharacterBudgetWhenCompactionFails(t *testing.T) {
	completer := &compactingCompleter{reply: strings.Repeat("r", chatmemory.MessageRunes+50), summaryErr: errSummaryDown}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)

	for i := 1; i <= 8; i++ {
		if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, fmt.Sprintf("m%d", i)); err != nil {
			t.Fatalf("Send(m%d) error = %v", i, err)
		}
	}
	history := completer.lastReply.History
	total := 0
	for _, turn := range history {
		size := len([]rune(turn.Content))
		if size > chatmemory.MessageRunes+1 {
			t.Fatalf("history message = %d runes, want at most %d", size, chatmemory.MessageRunes+1)
		}
		total += size
	}
	if total > chatmemory.LimitsFor(ai.MinContextTokens).Runes {
		t.Fatalf("history = %d runes, want at most %d", total, chatmemory.LimitsFor(ai.MinContextTokens).Runes)
	}
	// Seven earlier exchanges of ~1,200 runes each: only the newest six fit.
	if len(history) != 12 || history[0].Content != "m2" || history[len(history)-2].Content != "m7" {
		t.Fatalf("history = %d messages starting %q, want exchanges m2..m7", len(history), history[0].Content)
	}
}

func TestSend_sendsThePrepromptAsPreferencesOutsideTheRules(t *testing.T) {
	completer := &fakeCompleter{reply: "ok"}
	service, _, fixture := newTestService(t, &fakeRetriever{}, completer, nil)
	if _, err := fixture.DB().Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, 'now')`, prepromptSettingKey, "  Me trate como amiga.  "); err != nil {
		t.Fatalf("save preprompt: %v", err)
	}

	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "oi"); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	conv := completer.lastConversation
	if conv.Preferences != "Me trate como amiga." {
		t.Fatalf("preferences = %q, want the trimmed pre-prompt", conv.Preferences)
	}
	if strings.Contains(conv.System, "amiga") {
		t.Fatalf("pre-prompt must not be mixed into the fixed rules: %q", conv.System)
	}
}

func TestRetrievalQuery_searchesShortFollowUpsWithThePreviousQuestion(t *testing.T) {
	history := []ai.Turn{
		{Role: ai.RoleUser, Content: "O que a fase clara produz?"},
		{Role: ai.RoleAssistant, Content: "ATP e NADPH."},
	}
	if got := retrievalQuery("explica melhor isso", history, lastReply(history)); got != "O que a fase clara produz?\nATP e NADPH.\nexplica melhor isso" {
		t.Fatalf("short follow-up query = %q", got)
	}
	long := "Quais são as fases da Revolução Francesa e quando começou?"
	if got := retrievalQuery(long, history, lastReply(history)); got != long {
		t.Fatalf("long message query = %q, want the message alone", got)
	}
	if got := retrievalQuery("oi", nil, lastReply(nil)); got != "oi" {
		t.Fatalf("first message query = %q, want the message alone", got)
	}
}

func TestSend_retrievesShortFollowUpsWithThePreviousQuestion(t *testing.T) {
	retriever := &fakeRetriever{hits: photosynthesisHits()}
	service, _, _ := newTestService(t, retriever, &fakeCompleter{reply: "ok"}, nil)

	for _, msg := range []string{"O que a fase clara produz?", "explica melhor"} {
		if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, msg); err != nil {
			t.Fatalf("Send(%q) error = %v", msg, err)
		}
	}
	if retriever.query != "O que a fase clara produz?\nok\nexplica melhor" {
		t.Fatalf("retrieval query = %q", retriever.query)
	}
}

// The offer at the end of a reply longer than chatmemory.MessageRunes is cut
// from the history the model gets, but "sim" must still be searched with it.
func TestSend_searchesAFollowUpWithTheEndOfALongReply(t *testing.T) {
	retriever := &fakeRetriever{}
	reply := strings.Repeat("a", chatmemory.MessageRunes+200) + " Quer saber da Batalha de Estalingrado?"
	completer := &fakeCompleter{reply: reply}
	service, _, _ := newTestService(t, retriever, completer, nil)

	for _, msg := range []string{"me conta da guerra", "sim"} {
		if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, msg); err != nil {
			t.Fatalf("Send(%q) error = %v", msg, err)
		}
	}
	if !strings.HasSuffix(retriever.query, "Quer saber da Batalha de Estalingrado?\nsim") {
		t.Fatalf("retrieval query lost the offer: %q", retriever.query)
	}
}

func TestNewConversation_startsEmptyAndKeepsEarlierMessages(t *testing.T) {
	completer := &fakeCompleter{reply: "ok"}
	service, _, fixture := newTestService(t, &fakeRetriever{}, completer, nil)

	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "primeira conversa"); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if err := service.NewConversation(); err != nil {
		t.Fatalf("NewConversation() error = %v", err)
	}
	messages, err := service.ListMessages()
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("messages after New chat = %+v, want none", messages)
	}

	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "segunda conversa"); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if len(completer.lastConversation.History) != 0 {
		t.Fatalf("history after New chat = %+v, want none", completer.lastConversation.History)
	}
	messages, err = service.ListMessages()
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(messages) != 2 || messages[0].Body != "segunda conversa" {
		t.Fatalf("messages = %+v, want only the new conversation", messages)
	}

	var total int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM general_chat_messages`).Scan(&total); err != nil {
		t.Fatalf("count messages: %v", err)
	}
	if total != 4 {
		t.Fatalf("stored messages = %d, want 4: New chat must not delete history", total)
	}
}

func TestNewConversation_refusedWhileReplyIsGenerating(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)
	service.running.Store(true)
	defer service.running.Store(false)

	if err := service.NewConversation(); err != ErrSendInProgress {
		t.Fatalf("NewConversation() = %v, want ErrSendInProgress", err)
	}
}
