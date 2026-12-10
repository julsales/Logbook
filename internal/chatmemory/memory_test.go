package chatmemory

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"logbook/internal/ai"
)

type memStore struct {
	state    State
	messages []Message
	saveErr  error
	saves    int
}

func (s *memStore) State() (State, error) { return s.state, nil }

func (s *memStore) MessagesAfter(_, afterID int64) ([]Message, error) {
	var out []Message
	for _, m := range s.messages {
		if m.ID > afterID {
			out = append(out, m)
		}
	}
	return out, nil
}

func (s *memStore) SaveSummary(_ int64, summary string, through int64) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.saves++
	s.state.Summary, s.state.SummaryThrough = summary, through
	return nil
}

// exchanges stores n user/assistant pairs: u1, a1, u2, a2...
func exchanges(n int, reply string) *memStore {
	store := &memStore{state: State{ThreadID: 1}}
	for i := 1; i <= n; i++ {
		store.messages = append(store.messages,
			Message{ID: int64(2*i - 1), Role: ai.RoleUser, Body: fmt.Sprintf("u%d", i)},
			Message{ID: int64(2 * i), Role: ai.RoleAssistant, Body: reply})
	}
	return store
}

type summaryCompleter struct {
	summary string
	err     error
	calls   []ai.Conversation
}

func (c *summaryCompleter) Converse(_ context.Context, _ string, conv ai.Conversation, onDelta func(string)) (string, error) {
	c.calls = append(c.calls, conv)
	if onDelta != nil {
		return "", errors.New("summary calls must not stream")
	}
	return c.summary, c.err
}

func TestRecall_noThreadYetHasNoHistory(t *testing.T) {
	completer := &summaryCompleter{}
	got, err := Memory{Completer: completer}.Recall(context.Background(), &memStore{}, "m", ai.MinContextTokens)
	if err != nil || got.Summary != "" || len(got.History) != 0 || len(completer.calls) != 0 {
		t.Fatalf("Recall() = %+v, %v; calls %d", got, err, len(completer.calls))
	}
}

func TestRecall_sendsEarlierMessagesAsTurnsOldestFirst(t *testing.T) {
	store := exchanges(2, "a")
	got, err := Memory{Completer: &summaryCompleter{}}.Recall(context.Background(), store, "m", ai.MinContextTokens)
	if err != nil {
		t.Fatalf("Recall() error = %v", err)
	}
	want := []ai.Turn{{Role: ai.RoleUser, Content: "u1"}, {Role: ai.RoleAssistant, Content: "a"}, {Role: ai.RoleUser, Content: "u2"}, {Role: ai.RoleAssistant, Content: "a"}}
	if fmt.Sprint(got.History) != fmt.Sprint(want) {
		t.Fatalf("history = %+v, want %+v", got.History, want)
	}
}

func TestRecall_compactsPastTheLimitsAndKeepsTheNewestVerbatim(t *testing.T) {
	store := exchanges(11, "a") // 22 messages: past the 20 of the 8k window
	completer := &summaryCompleter{summary: "- name: Ju"}
	got, err := Memory{Completer: completer}.Recall(context.Background(), store, "m", ai.MinContextTokens)
	if err != nil {
		t.Fatalf("Recall() error = %v", err)
	}
	if len(completer.calls) != 1 || completer.calls[0].System != SummarizerSystem {
		t.Fatalf("summary calls = %+v", completer.calls)
	}
	if got.Summary != "- name: Ju" || len(got.History) != KeepVerbatimMessages || got.History[0].Content != "u8" {
		t.Fatalf("Recall() = %+v, want the summary and the newest %d messages", got, KeepVerbatimMessages)
	}
	if store.state.SummaryThrough != 14 {
		t.Fatalf("summary through = %d, want 14 (a7)", store.state.SummaryThrough)
	}
}

func TestRecall_failedSummaryKeepsThePreviousOneAndTrimsHistory(t *testing.T) {
	for name, tc := range map[string]struct {
		completer *summaryCompleter
		saveErr   error
	}{
		"call fails":  {completer: &summaryCompleter{err: errors.New("down")}},
		"empty reply": {completer: &summaryCompleter{summary: "  "}},
		"save fails":  {completer: &summaryCompleter{summary: "- new"}, saveErr: errors.New("disk")},
	} {
		t.Run(name, func(t *testing.T) {
			store := exchanges(11, "a")
			store.state.Summary = "- old"
			store.saveErr = tc.saveErr
			got, err := Memory{Completer: tc.completer}.Recall(context.Background(), store, "m", ai.MinContextTokens)
			if err != nil {
				t.Fatalf("Recall() error = %v", err)
			}
			limits := LimitsFor(ai.MinContextTokens)
			if got.Summary != "- old" || len(got.History) != limits.Messages || got.History[len(got.History)-1].Content != "a" {
				t.Fatalf("Recall() = %+v, want the old summary and the newest %d messages", got, limits.Messages)
			}
		})
	}
}

func TestRecall_historyStaysWithinTheCharacterBudget(t *testing.T) {
	store := exchanges(6, strings.Repeat("r", MessageRunes+50))
	got, err := Memory{Completer: &summaryCompleter{err: errors.New("down")}}.Recall(context.Background(), store, "m", ai.MinContextTokens)
	if err != nil {
		t.Fatalf("Recall() error = %v", err)
	}
	total := 0
	for _, turn := range got.History {
		total += len([]rune(turn.Content))
	}
	if total > LimitsFor(ai.MinContextTokens).Runes || got.History[len(got.History)-1].Content[:1] != "r" {
		t.Fatalf("history = %d runes in %d messages", total, len(got.History))
	}
}

func TestRecall_capsTheStoredSummary(t *testing.T) {
	store := exchanges(11, "a")
	completer := &summaryCompleter{summary: strings.Repeat("s", summaryMaxRunes+200)}
	got, err := Memory{Completer: completer}.Recall(context.Background(), store, "m", ai.MinContextTokens)
	if err != nil {
		t.Fatalf("Recall() error = %v", err)
	}
	if n := len([]rune(got.Summary)); n > summaryMaxRunes+1 || store.state.Summary != got.Summary {
		t.Fatalf("summary = %d runes, want at most %d and stored", n, summaryMaxRunes+1)
	}
}

func TestSummarizerDocument_cutsLongMessagesAndLabelsSpeakers(t *testing.T) {
	doc := summarizerDocument("", []Message{
		{Role: ai.RoleUser, Body: "me chama de Ju"},
		{Role: ai.RoleAssistant, Body: strings.Repeat("x", MessageRunes+100)},
	})
	if !strings.Contains(doc, "Current summary:\n(empty)") || !strings.Contains(doc, "Student: me chama de Ju") {
		t.Fatalf("document = %q", doc)
	}
	if strings.Count(doc, "x") > MessageRunes {
		t.Fatalf("assistant message not cut: %d runes", strings.Count(doc, "x"))
	}
}

func TestLimitsFor_growsHistoryWithTheContextWindow(t *testing.T) {
	cases := []struct {
		tokens int
		want   Limits
	}{
		{4096, Limits{Messages: 20, Runes: 8000, KeepVerbatim: 8}},
		{8192, Limits{Messages: 20, Runes: 8000, KeepVerbatim: 8}},
		{16384, Limits{Messages: 40, Runes: 8000 + 8192*3, KeepVerbatim: 16}},
		{32768, Limits{Messages: 60, Runes: maxHistoryRunes, KeepVerbatim: 24}},
		{65536, Limits{Messages: 60, Runes: maxHistoryRunes, KeepVerbatim: 24}},
	}
	for _, tc := range cases {
		if got := LimitsFor(tc.tokens); got != tc.want {
			t.Fatalf("LimitsFor(%d) = %+v, want %+v", tc.tokens, got, tc.want)
		}
	}
}

// History cuts each message to MessageRunes, but an offer at the end of a
// long reply must still reach the search for "sim".
func TestRecall_keepsTheWholeLatestReply(t *testing.T) {
	reply := strings.Repeat("a", MessageRunes+200) + " Quer saber da Batalha de Estalingrado?"
	got, err := Memory{Completer: &summaryCompleter{}}.Recall(context.Background(), exchanges(1, reply), "m", ai.MinContextTokens)
	if err != nil {
		t.Fatalf("Recall() error = %v", err)
	}
	if got.LastReply != reply {
		t.Fatalf("LastReply = %d runes, want the whole reply of %d", len([]rune(got.LastReply)), len([]rune(reply)))
	}
	last := got.History[len(got.History)-1].Content
	if len([]rune(last)) > MessageRunes {
		t.Fatalf("history exceeded MessageRunes: %d > %d", len([]rune(last)), MessageRunes)
	}
	if !strings.Contains(last, "Estalingrado") {
		t.Fatalf("history dropped closing offer from latest assistant reply: %q", last)
	}

	store := exchanges(1, "a")
	store.messages = append(store.messages, Message{ID: 3, Role: ai.RoleUser, Body: "u2"})
	got, err = Memory{Completer: &summaryCompleter{}}.Recall(context.Background(), store, "m", ai.MinContextTokens)
	if err != nil || got.LastReply != "" {
		t.Fatalf("LastReply = %q, %v; want none when the user wrote last", got.LastReply, err)
	}
}
