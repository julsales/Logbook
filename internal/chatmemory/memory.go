package chatmemory

import (
	"context"
	"log/slog"
	"strings"

	"logbook/internal/ai"
)

// Compaction keeps long conversations inside the context window without
// forgetting their start (ADR 0038). Only chat messages count: the note or the
// retrieved notes are rebuilt for each send and never enter history, so a
// large note cannot set it off. When the messages after the summary pass the
// limits for the window, the older ones are folded into a rolling summary by
// the chat model, and what stays verbatim is at most KeepVerbatim messages and
// half the history budget. That gap means a summary call happens every few
// exchanges at most, never on every turn.
const (
	// summaryMaxRunes caps the stored summary (~150 words asked, ~400 tokens).
	summaryMaxRunes = 1500

	// SummarizerSystem is the system text of a summary call.
	SummarizerSystem = "You maintain a short memory of a study chat between a student and an assistant. Update the current summary with the new messages. Keep: the student's name and how they want to be addressed; preferences and instructions they gave about answers (language, length, tone); topics discussed and the conclusions reached; open questions. Write at most 150 words as short bullet points. Only state what the messages say; never invent facts. When something changed, keep only the latest version. Do not copy text from study notes, sources or citations; mention the topic instead. Reply with the updated summary only."
	summarizerTask   = "Update the summary. The current summary and the new messages are below."
)

// State is a thread with its rolling summary. SummaryThrough is the last
// message folded into Summary; ThreadID 0 means the thread has no messages yet.
type State struct {
	ThreadID       int64
	Summary        string
	SummaryThrough int64
}

// Message is one stored chat message.
type Message struct {
	ID   int64
	Role string
	Body string
}

// Store keeps one chat's threads.
type Store interface {
	// State returns the thread the next message belongs to.
	State() (State, error)
	// MessagesAfter returns the thread's messages with an id above afterID,
	// oldest first.
	MessagesAfter(threadID, afterID int64) ([]Message, error)
	SaveSummary(threadID int64, summary string, throughMessageID int64) error
}

// Converser is the chat model, used for summary calls.
type Converser interface {
	Converse(ctx context.Context, modelID string, conv ai.Conversation, onDelta func(string)) (string, error)
}

// Memory recalls a chat's conversation for the next message.
type Memory struct {
	Completer Converser
	Logger    *slog.Logger
	// Name labels log lines, such as "chat" or "general chat".
	Name string
}

// Recall is what a send carries of the conversation so far.
type Recall struct {
	// ThreadID is the thread the summary and history come from; a send
	// stores its exchange there even if another thread becomes current.
	ThreadID int64
	Summary  string
	// History holds the earlier messages after the summary, oldest first,
	// each cut to MessageRunes.
	History []ai.Turn
	// LastReply is the whole newest message when the assistant wrote it, so
	// an offer at the end of a long reply is not lost to the cut.
	LastReply string
}

// Recall compacts the thread when it passed the limits for the window and
// returns its summary and the earlier messages to send. A failed summary call
// keeps the previous summary; the send goes on with trimmed history.
func (m Memory) Recall(ctx context.Context, store Store, modelID string, contextTokens int) (Recall, error) {
	state, err := store.State()
	if err != nil {
		return Recall{}, err
	}
	if state.ThreadID == 0 {
		return Recall{}, nil
	}
	messages, err := store.MessagesAfter(state.ThreadID, state.SummaryThrough)
	if err != nil {
		return Recall{}, err
	}
	limits := LimitsFor(contextTokens)
	lastReply := latestReply(messages)
	summary := state.Summary
	if needsCompaction(messages, limits) && strings.TrimSpace(modelID) != "" {
		older := messages[:len(messages)-verbatimTail(messages, limits)]
		if updated, ok := m.summarize(ctx, store, modelID, state, older); ok {
			summary = updated
			messages = messages[len(older):]
		}
	}
	return Recall{ThreadID: state.ThreadID, Summary: summary, History: recentTurns(messages, limits), LastReply: lastReply}, nil
}

// latestReply is the body of the newest message when the assistant wrote it.
func latestReply(messages []Message) string {
	if len(messages) == 0 || messages[len(messages)-1].Role != ai.RoleAssistant {
		return ""
	}
	return strings.TrimSpace(messages[len(messages)-1].Body)
}

func (m Memory) summarize(ctx context.Context, store Store, modelID string, state State, older []Message) (string, bool) {
	summary, err := m.Completer.Converse(ctx, modelID, ai.Conversation{
		System:       SummarizerSystem,
		Instructions: summarizerTask,
		Document:     summarizerDocument(state.Summary, older),
	}, nil)
	summary = TruncateRunes(strings.TrimSpace(summary), summaryMaxRunes)
	if err != nil || summary == "" {
		m.warn("compaction failed", modelID)
		return "", false
	}
	if err := store.SaveSummary(state.ThreadID, summary, older[len(older)-1].ID); err != nil {
		m.warn("compaction not saved", modelID)
		return "", false
	}
	if m.Logger != nil {
		m.Logger.Info(m.Name+" compacted", "model", modelID, "messages", len(older))
	}
	return summary, true
}

func (m Memory) warn(event, modelID string) {
	if m.Logger != nil {
		m.Logger.Warn(m.Name+" "+event, "model", modelID)
	}
}

// recentTurns returns up to limits.Messages of the latest messages, oldest
// first. Each message is cut to MessageRunes and, newest first, messages are
// kept while their total stays within limits.Runes, so a long chat cannot
// crowd out the note or the retrieved notes.
func recentTurns(messages []Message, limits Limits) []ai.Turn {
	if len(messages) > limits.Messages {
		messages = messages[len(messages)-limits.Messages:]
	}
	start, used := len(messages), 0
	for i := len(messages) - 1; i >= 0; i-- {
		size := len([]rune(TruncateRunes(messages[i].Body, MessageRunes)))
		if used+size > limits.Runes {
			break
		}
		used += size
		start = i
	}
	turns := make([]ai.Turn, 0, len(messages)-start)
	slice := messages[start:]
	for i, m := range slice {
		content := TruncateRunes(m.Body, MessageRunes)
		if i == len(slice)-1 && m.Role == ai.RoleAssistant {
			content = truncateMiddleRunes(m.Body, MessageRunes)
		}
		turns = append(turns, ai.Turn{Role: m.Role, Content: content})
	}
	return turns
}

// truncateMiddleRunes keeps both the start and the closing tail (e.g. an offer
// or follow-up question) of a long assistant reply within the rune budget.
func truncateMiddleRunes(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	const ellipsis = "\n...\n"
	sep := []rune(ellipsis)
	if maxRunes <= len(sep)+2 {
		return string(runes[:maxRunes])
	}
	budget := maxRunes - len(sep)
	head := budget * 2 / 5
	tail := budget - head
	return string(runes[:head]) + ellipsis + string(runes[len(runes)-tail:])
}

// verbatimTail is how many of the newest messages stay out of the summary:
// up to KeepVerbatim, within half the history budget, whole exchanges only.
func verbatimTail(messages []Message, limits Limits) int {
	kept, total := 0, 0
	for i := len(messages) - 1; i >= 0 && kept < limits.KeepVerbatim; i-- {
		size := len([]rune(TruncateRunes(messages[i].Body, MessageRunes)))
		if total+size > limits.Runes/2 {
			break
		}
		total += size
		kept++
	}
	return kept - kept%2
}

func needsCompaction(messages []Message, limits Limits) bool {
	if len(messages) <= limits.KeepVerbatim {
		return false
	}
	if len(messages) > limits.Messages {
		return true
	}
	total := 0
	for _, m := range messages {
		total += len([]rune(TruncateRunes(m.Body, MessageRunes)))
	}
	return total > limits.Runes
}

// summarizerDocument is reference material for the summary call: the current
// summary and the messages to fold in, each cut like history.
func summarizerDocument(summary string, messages []Message) string {
	var b strings.Builder
	b.WriteString("Current summary:\n")
	if strings.TrimSpace(summary) == "" {
		b.WriteString("(empty)")
	} else {
		b.WriteString(summary)
	}
	b.WriteString("\n\nNew messages:")
	for _, m := range messages {
		speaker := "Student"
		if m.Role == ai.RoleAssistant {
			speaker = "Assistant"
		}
		b.WriteString("\n")
		b.WriteString(speaker)
		b.WriteString(": ")
		b.WriteString(TruncateRunes(m.Body, MessageRunes))
	}
	return b.String()
}
