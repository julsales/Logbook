package generalchat

import "logbook/internal/ai"

// historyLimits size the conversation part of a prompt for one context window.
type historyLimits struct {
	// messages and runes cap the earlier messages sent verbatim; past either,
	// the older ones are compacted into the summary.
	messages int
	runes    int
	// keepVerbatim is how many of the newest messages stay out of a summary.
	keepVerbatim int
}

const (
	// maxHistoryRunes caps history in large windows: past ~11k tokens of chat,
	// a summary serves small models better than a longer transcript.
	maxHistoryRunes = 40000
	maxHistoryCount = 60
	// extraRunesPerToken converts window tokens above the minimum into history
	// characters. Portuguese runs at ~3.5-4 characters per token; 3 keeps room
	// for the reply.
	extraRunesPerToken = 3
)

// limitsFor scales history with the window. At ai.MinContextTokens it is the
// 8k layout from ADR 0037 (20 messages, 8,000 characters); every extra token
// goes to history, up to maxHistoryRunes and maxHistoryCount.
func limitsFor(contextTokens int) historyLimits {
	if contextTokens <= ai.MinContextTokens {
		return historyLimits{messages: historyMessages, runes: historyBudgetRunes, keepVerbatim: keepVerbatimMessages}
	}
	runes := min(historyBudgetRunes+(contextTokens-ai.MinContextTokens)*extraRunesPerToken, maxHistoryRunes)
	messages := min(historyMessages*contextTokens/ai.MinContextTokens, maxHistoryCount)
	// Keep two fifths verbatim, an even number so whole exchanges stay.
	keep := messages * 2 / 5
	keep -= keep % 2
	return historyLimits{messages: messages, runes: runes, keepVerbatim: keep}
}
