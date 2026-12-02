package generalchat

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func send(t *testing.T, service *Service, message string) {
	t.Helper()
	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, message); err != nil {
		t.Fatalf("Send(%q) error = %v", message, err)
	}
}

func listConversations(t *testing.T, service *Service) []Conversation {
	t.Helper()
	conversations, err := service.ListConversations()
	if err != nil {
		t.Fatalf("ListConversations() error = %v", err)
	}
	return conversations
}

func TestListConversations_newestActivityFirstWithTitles(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)

	send(t, service, "  Primeira\n conversa sobre fotossíntese  ")
	if err := service.NewConversation(); err != nil {
		t.Fatalf("NewConversation() error = %v", err)
	}
	long := strings.Repeat("palavra ", 20)
	send(t, service, long)

	got := listConversations(t, service)
	if len(got) != 2 {
		t.Fatalf("conversations = %+v, want 2", got)
	}
	if want := strings.TrimSpace(long[:titleRunes]) + "…"; got[0].Title != want || !got[0].Current || got[0].MessageCount != 2 {
		t.Fatalf("first = %+v, want the newest conversation titled %q, current, 2 messages", got[0], want)
	}
	if got[1].Title != "Primeira conversa sobre fotossíntese" || got[1].Current || got[1].CreatedAt == "" || got[1].UpdatedAt == "" {
		t.Fatalf("second = %+v, want the earlier conversation on one line", got[1])
	}

	// Activity, not creation, orders the list: a message in the older
	// conversation moves it to the top.
	if err := service.OpenConversation(got[1].ID); err != nil {
		t.Fatalf("OpenConversation() error = %v", err)
	}
	send(t, service, "de volta")
	if again := listConversations(t, service); again[0].ID != got[1].ID || !again[0].Current {
		t.Fatalf("after a send in the older one = %+v, want it first and current", again)
	}
}

func TestListConversations_showsOnlyTheCurrentEmptyConversation(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)

	if got := listConversations(t, service); len(got) != 1 || got[0].Title != "" || !got[0].Current || got[0].MessageCount != 0 {
		t.Fatalf("fresh workspace = %+v, want the empty current conversation", got)
	}
	send(t, service, "olá")
	for i := 0; i < 2; i++ {
		if err := service.NewConversation(); err != nil {
			t.Fatalf("NewConversation() error = %v", err)
		}
	}
	got := listConversations(t, service)
	if len(got) != 2 || !got[0].Current || got[0].MessageCount != 0 || got[1].Title != "olá" {
		t.Fatalf("conversations = %+v, want the empty current one first and the earlier one; no abandoned empty one", got)
	}
}

func TestOpenConversation_continuesThatConversationsHistoryAndSummary(t *testing.T) {
	completer := &compactingCompleter{reply: "ok", summary: "- A usuária se chama Ju."}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)

	sendAll(t, service, 1, 12) // compacts this conversation once
	if len(completer.summaries) != 1 {
		t.Fatalf("summary calls = %d, want 1", len(completer.summaries))
	}
	first := listConversations(t, service)[0].ID
	if err := service.NewConversation(); err != nil {
		t.Fatalf("NewConversation() error = %v", err)
	}
	send(t, service, "outra conversa")
	if completer.lastReply.Summary != "" || len(completer.lastReply.History) != 0 {
		t.Fatalf("new conversation saw the old memory: %+v", completer.lastReply)
	}

	if err := service.OpenConversation(first); err != nil {
		t.Fatalf("OpenConversation() error = %v", err)
	}
	messages, err := service.ListMessages()
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(messages) != 24 || messages[0].Body != "m1" || messages[0].ThreadID != first {
		t.Fatalf("messages after open = %d (first %+v), want the 24 of the first conversation", len(messages), messages[0])
	}
	send(t, service, "m13")
	reply := completer.lastReply
	if reply.Summary != "- A usuária se chama Ju." || len(reply.History) == 0 || reply.History[len(reply.History)-2].Content != "m12" {
		t.Fatalf("reply after open = summary %q, history %+v; want the first conversation's", reply.Summary, reply.History)
	}

	// New chat after reopening still starts an empty conversation.
	if err := service.NewConversation(); err != nil {
		t.Fatalf("NewConversation() error = %v", err)
	}
	send(t, service, "terceira")
	if completer.lastReply.Summary != "" || len(completer.lastReply.History) != 0 {
		t.Fatalf("New chat after open kept memory: %+v", completer.lastReply)
	}
}

func TestOpenConversation_refusedWhileReplyIsGenerating(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)
	send(t, service, "olá")
	id := listConversations(t, service)[0].ID
	service.running.Store(true)
	defer service.running.Store(false)

	if err := service.OpenConversation(id); err != ErrSendInProgress {
		t.Fatalf("OpenConversation() = %v, want ErrSendInProgress", err)
	}
}

func TestOpenConversation_unknownIDKeepsTheCurrentOne(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)
	send(t, service, "olá")

	if err := service.OpenConversation(9999); !errors.Is(err, ErrNoConversation) {
		t.Fatalf("OpenConversation(9999) = %v, want ErrNoConversation", err)
	}
	if messages, err := service.ListMessages(); err != nil || len(messages) != 2 {
		t.Fatalf("messages = %d, %v; want the current conversation unchanged", len(messages), err)
	}
}

// Workspaces from before migration 011 have opened_order 0 on every thread:
// the newest one stays current, as it was.
func TestCurrentConversation_fallsBackToTheNewestThreadOnOldWorkspaces(t *testing.T) {
	service, _, fixture := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)
	send(t, service, "antiga")
	if err := service.NewConversation(); err != nil {
		t.Fatalf("NewConversation() error = %v", err)
	}
	send(t, service, "nova")
	if _, err := fixture.DB().Exec(`UPDATE general_chat_threads SET opened_order = 0`); err != nil {
		t.Fatalf("reset opened_order: %v", err)
	}

	messages, err := service.ListMessages()
	if err != nil || len(messages) != 2 || messages[0].Body != "nova" {
		t.Fatalf("messages = %+v, %v; want the newest conversation", messages, err)
	}
	if got := listConversations(t, service); !got[0].Current || got[0].Title != "nova" {
		t.Fatalf("conversations = %+v, want the newest current", got)
	}
}
