// Package chatmemory gives a chat its conversation memory: the earlier
// messages sent back to the model as turns and the rolling summary that folds
// in the older ones (ADRs 0037, 0038, 0040). Both the note side chat and the
// general chat use it; each stores its own threads through a Store.
package chatmemory

import "logbook/internal/ai"

// Limits size the conversation part of a prompt for one context window.
type Limits struct {
	// Messages and Runes cap the earlier messages sent verbatim; past either,
	// the older ones are compacted into the summary.
	Messages int
	Runes    int
	// KeepVerbatim is how many of the newest messages stay out of a summary.
	KeepVerbatim int
}

const (
	// MessageRunes caps each earlier message sent back to the model.
	MessageRunes = 1200

	// At the minimum window (ai.MinContextTokens, 8192) the prompt must fit or
	// Ollama drops its start. At roughly 3.5 characters per token: system
	// message with the pre-prompt ~2,000 chars (~600 tokens), history up to
	// minHistoryRunes (~2,300 tokens), the note or retrieved notes ~6,400
	// chars (~1,800 tokens), which leaves over 3,000 tokens for the latest
	// message and the reply.
	//
	// minHistoryMessages caps the earlier messages sent with a new one: the
	// last ten exchanges. With ten messages a name given in the second
	// exchange was forgotten by the eighth.
	minHistoryMessages = 20
	// minHistoryRunes caps the history's total size; the newest messages are
	// kept first.
	minHistoryRunes = 8000
	// KeepVerbatimMessages is what stays verbatim at the minimum window.
	KeepVerbatimMessages = 8

	// maxHistoryRunes caps history in large windows: past ~11k tokens of chat,
	// a summary serves small models better than a longer transcript.
	maxHistoryRunes = 40000
	maxHistoryCount = 60
	// extraRunesPerToken converts window tokens above the minimum into history
	// characters. Portuguese runs at ~3.5-4 characters per token; 3 keeps room
	// for the reply.
	extraRunesPerToken = 3
)

// LimitsFor scales history with the window. At ai.MinContextTokens it is the
// 8k layout from ADR 0037 (20 messages, 8,000 characters); every extra token
// goes to history, up to maxHistoryRunes and maxHistoryCount.
func LimitsFor(contextTokens int) Limits {
	if contextTokens <= ai.MinContextTokens {
		return Limits{Messages: minHistoryMessages, Runes: minHistoryRunes, KeepVerbatim: KeepVerbatimMessages}
	}
	runes := min(minHistoryRunes+(contextTokens-ai.MinContextTokens)*extraRunesPerToken, maxHistoryRunes)
	messages := min(minHistoryMessages*contextTokens/ai.MinContextTokens, maxHistoryCount)
	// Keep two fifths verbatim, an even number so whole exchanges stay.
	keep := messages * 2 / 5
	keep -= keep % 2
	return Limits{Messages: messages, Runes: runes, KeepVerbatim: keep}
}

// TruncateRunes cuts text to limit runes, marking the cut with an ellipsis.
func TruncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
