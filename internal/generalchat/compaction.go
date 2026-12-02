package generalchat

import (
	"context"
	"strings"

	"logbook/internal/ai"
)

// Compaction keeps long conversations inside the context window without
// forgetting their start (ADR 0038). Only chat messages count: retrieved notes
// are rebuilt for each send and never enter history, so a large note cannot
// set it off. When the messages after the summary pass the history limits for
// the window, the older ones are folded into a rolling summary by the chat
// model, and what stays verbatim is at most keepVerbatim messages and half the
// history budget. That gap means a summary call happens every few exchanges
// at most, never on every turn.
const (
	// keepVerbatimMessages is what stays verbatim at the minimum window.
	keepVerbatimMessages = 8
	// summaryMaxRunes caps the stored summary (~150 words asked, ~400 tokens).
	summaryMaxRunes = 1500

	summarizerSystem = "You maintain a short memory of a study chat between a student and an assistant. Update the current summary with the new messages. Keep: the student's name and how they want to be addressed; preferences and instructions they gave about answers (language, length, tone); topics discussed and the conclusions reached; open questions. Write at most 150 words as short bullet points. Only state what the messages say; never invent facts. When something changed, keep only the latest version. Do not copy text from study notes, sources or citations; mention the topic instead. Reply with the updated summary only."
	summarizerTask   = "Update the summary. The current summary and the new messages are below."
)

type conversationState struct {
	threadID       int64
	summary        string
	summaryThrough int64
}

type storedMessage struct {
	id   int64
	role string
	body string
}

// compact folds the older unsummarized messages into the summary when the
// conversation passed the trigger and returns the summary to send. A failed
// summary call keeps the previous summary; the send goes on with trimmed
// history, as before compaction existed.
func (s *Service) compact(ctx context.Context, repo *repository, modelID string, state conversationState, limits historyLimits) string {
	messages, err := repo.messagesAfter(state.threadID, state.summaryThrough)
	if err != nil || !needsCompaction(messages, limits) {
		return state.summary
	}
	older := messages[:len(messages)-verbatimTail(messages, limits)]
	summary, err := s.completer.Converse(ctx, modelID, ai.Conversation{
		System:       summarizerSystem,
		Instructions: summarizerTask,
		Document:     summarizerDocument(state.summary, older),
	}, nil)
	summary = truncateRunes(strings.TrimSpace(summary), summaryMaxRunes)
	if err != nil || summary == "" {
		if s.logger != nil {
			s.logger.Warn("general chat compaction failed", "model", modelID)
		}
		return state.summary
	}
	if err := repo.saveSummary(state.threadID, summary, older[len(older)-1].id); err != nil {
		if s.logger != nil {
			s.logger.Warn("general chat compaction not saved", "model", modelID)
		}
		return state.summary
	}
	if s.logger != nil {
		s.logger.Info("general chat compacted", "model", modelID, "messages", len(older))
	}
	return summary
}

// verbatimTail is how many of the newest messages stay out of the summary:
// up to keepVerbatim, within half the history budget, whole exchanges only.
func verbatimTail(messages []storedMessage, limits historyLimits) int {
	kept, total := 0, 0
	for i := len(messages) - 1; i >= 0 && kept < limits.keepVerbatim; i-- {
		size := len([]rune(truncateRunes(messages[i].body, historyMessageRunes)))
		if total+size > limits.runes/2 {
			break
		}
		total += size
		kept++
	}
	return kept - kept%2
}

func needsCompaction(messages []storedMessage, limits historyLimits) bool {
	if len(messages) <= limits.keepVerbatim {
		return false
	}
	if len(messages) > limits.messages {
		return true
	}
	total := 0
	for _, m := range messages {
		total += len([]rune(truncateRunes(m.body, historyMessageRunes)))
	}
	return total > limits.runes
}

// summarizerDocument is reference material for the summary call: the current
// summary and the messages to fold in, each cut like history.
func summarizerDocument(summary string, messages []storedMessage) string {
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
		if m.role == ai.RoleAssistant {
			speaker = "Assistant"
		}
		b.WriteString("\n")
		b.WriteString(speaker)
		b.WriteString(": ")
		b.WriteString(truncateRunes(m.body, historyMessageRunes))
	}
	return b.String()
}
