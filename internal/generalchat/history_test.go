package generalchat

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"logbook/internal/rag"
)

// twoConversations sends one exchange in each and returns them, the newest
// (and current) one first.
func twoConversations(t *testing.T, service *Service) (newer, older Conversation) {
	t.Helper()
	send(t, service, "Causas da Revolução Francesa")
	if err := service.NewConversation(); err != nil {
		t.Fatalf("NewConversation() error = %v", err)
	}
	send(t, service, "Onde acontece a glicólise?")
	got := listConversations(t, service)
	if len(got) != 2 {
		t.Fatalf("conversations = %+v, want 2", got)
	}
	return got[0], got[1]
}

func relevantHit() []rag.Hit {
	return []rag.Hit{{SourceKind: rag.SourceKindNote, SourceID: 3, Title: "Cells", Text: "ATP.", Score: 0.9}}
}

func countRows(t *testing.T, service *Service, query string) int {
	t.Helper()
	current, err := service.currentWorkspace()
	if err != nil {
		t.Fatalf("currentWorkspace() error = %v", err)
	}
	var count int
	if err := current.DB().QueryRow(query).Scan(&count); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return count
}

func TestRenameConversation_replacesTheTitleUntilCleared(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)
	_, older := twoConversations(t, service)

	if err := service.RenameConversation(older.ID, "  História:\n prova de sexta  "); err != nil {
		t.Fatalf("RenameConversation() error = %v", err)
	}
	got := listConversations(t, service)
	if got[1].ID != older.ID || got[1].Title != "História: prova de sexta" {
		t.Fatalf("renamed = %+v, want the new title on one line, in the same place", got[1])
	}
	if got[0].Current != true {
		t.Fatalf("renaming must not switch conversations: %+v", got)
	}

	if err := service.RenameConversation(older.ID, strings.Repeat("é", maxTitleRunes+30)); err != nil {
		t.Fatalf("RenameConversation(long) error = %v", err)
	}
	if title := listConversations(t, service)[1].Title; len([]rune(title)) != maxTitleRunes {
		t.Fatalf("long title has %d runes, want %d", len([]rune(title)), maxTitleRunes)
	}

	if err := service.RenameConversation(older.ID, "   "); err != nil {
		t.Fatalf("RenameConversation(blank) error = %v", err)
	}
	if title := listConversations(t, service)[1].Title; title != "Causas da Revolução Francesa" {
		t.Fatalf("cleared title = %q, want the first message again", title)
	}

	if err := service.RenameConversation(999, "x"); !errors.Is(err, ErrNoConversation) {
		t.Fatalf("RenameConversation(unknown) error = %v, want ErrNoConversation", err)
	}
}

func TestDeleteConversation_removesItsMessagesAndCitations(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{hits: relevantHit()}, &fakeCompleter{reply: "ok"}, nil)
	newer, older := twoConversations(t, service)

	if err := service.DeleteConversation(older.ID); err != nil {
		t.Fatalf("DeleteConversation() error = %v", err)
	}
	got := listConversations(t, service)
	if len(got) != 1 || got[0].ID != newer.ID || !got[0].Current {
		t.Fatalf("conversations = %+v, want only the current one, still current", got)
	}
	if messages := countRows(t, service, `SELECT COUNT(*) FROM general_chat_messages`); messages != 2 {
		t.Fatalf("messages left = %d, want 2", messages)
	}
	if citations := countRows(t, service, `SELECT COUNT(*) FROM general_chat_citations`); citations != 1 {
		t.Fatalf("citations left = %d, want 1", citations)
	}
	if err := service.DeleteConversation(older.ID); !errors.Is(err, ErrNoConversation) {
		t.Fatalf("DeleteConversation(again) error = %v, want ErrNoConversation", err)
	}
}

func TestDeleteConversation_ofTheCurrentOneStartsAnEmptyOne(t *testing.T) {
	service, _, _ := newTestService(t, &fakeRetriever{}, &fakeCompleter{reply: "ok"}, nil)
	newer, older := twoConversations(t, service)

	if err := service.DeleteConversation(newer.ID); err != nil {
		t.Fatalf("DeleteConversation() error = %v", err)
	}
	got := listConversations(t, service)
	if len(got) != 2 || !got[0].Current || got[0].MessageCount != 0 || got[0].ID == newer.ID || got[1].ID != older.ID {
		t.Fatalf("conversations = %+v, want a new empty current one and the other kept", got)
	}
	messages, err := service.ListMessages()
	if err != nil || len(messages) != 0 {
		t.Fatalf("ListMessages() = %+v, %v, want an empty transcript", messages, err)
	}
}

func TestDeleteConversation_refusedWhileAReplyGenerates(t *testing.T) {
	completer := &blockingCompleter{started: make(chan struct{}, 1)}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	current := listConversations(t, service)[0]

	if _, err := service.StartSend(context.Background(), "gemma3:4b", ModeAsk, "olá"); err != nil {
		t.Fatalf("StartSend() error = %v", err)
	}
	select {
	case <-completer.started:
	case <-time.After(5 * time.Second):
		t.Fatal("send did not reach the model")
	}
	if err := service.DeleteConversation(current.ID); !errors.Is(err, ErrSendInProgress) {
		t.Fatalf("DeleteConversation() error = %v, want ErrSendInProgress", err)
	}
}

func TestSearchConversations_matchesTitlesAndMessagesIgnoringCaseAndAccents(t *testing.T) {
	completer := &fakeCompleter{reply: "A resposta cita a Queda da Bastilha."}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	newer, older := twoConversations(t, service)

	search := func(query string) []Conversation {
		t.Helper()
		got, err := service.SearchConversations(query)
		if err != nil {
			t.Fatalf("SearchConversations(%q) error = %v", query, err)
		}
		return got
	}

	if got := search("REVOLUCAO"); len(got) != 1 || got[0].ID != older.ID || got[0].Snippet != "" {
		t.Fatalf("title match = %+v, want the older conversation without a snippet", got)
	}
	if got := search("bastilha"); len(got) != 2 || got[0].ID != newer.ID || got[1].ID != older.ID ||
		!strings.Contains(got[0].Snippet, "Queda da Bastilha") {
		t.Fatalf("message match = %+v, want both, latest first, with the matching text", got)
	}
	if err := service.RenameConversation(older.ID, "Prova de sexta"); err != nil {
		t.Fatalf("RenameConversation() error = %v", err)
	}
	if got := search("sexta"); len(got) != 1 || got[0].ID != older.ID {
		t.Fatalf("custom title match = %+v", got)
	}
	// The first message is still searchable after the title changed.
	if got := search("francesa"); len(got) != 1 || got[0].ID != older.ID || !strings.Contains(got[0].Snippet, "Francesa") {
		t.Fatalf("first message after rename = %+v", got)
	}
	if got := search("fotossíntese"); len(got) != 0 {
		t.Fatalf("no match = %+v, want none", got)
	}
	if got := search("  "); len(got) != 2 {
		t.Fatalf("blank query = %+v, want every conversation", got)
	}
}

func TestSnippetAround_keepsTheMatchInALongMessage(t *testing.T) {
	body := strings.Repeat("antes ", 40) + "Mitocôndria produz\nATP " + strings.Repeat("depois ", 40)
	got, ok := snippetAround(body, foldText("mitocondria"))
	if !ok || !strings.Contains(got, "Mitocôndria produz ATP") || !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "…") {
		t.Fatalf("snippet = %q, %v", got, ok)
	}
	if runes := len([]rune(got)); runes > snippetRunes+2 {
		t.Fatalf("snippet has %d runes, want at most %d and two ellipses", runes, snippetRunes)
	}
}
