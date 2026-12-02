package generalchat

const (
	ModeAsk      = "ask"
	ModeExplain  = "explain"
	ModeSocratic = "socratic"
)

const (
	stylePrefixAsk      = "Answer study questions using only the retrieved notes."
	stylePrefixExplain  = "Teach the material from the retrieved sources in a clear explanatory style."
	stylePrefixSocratic = "Ask one Socratic question at a time based on the retrieved sources. Do not lecture."

	// conversationRules go in the system message with the mode style. Small
	// models given a rule against answering earlier questions again read it as
	// "ignore earlier turns" and forgot the user's name, their own replies and
	// instructions such as "answer in one sentence".
	conversationRules = "You are chatting with the user. This is one ongoing conversation: remember what the user told you in earlier turns, such as their name, preferences, and instructions about how to answer, and keep following them. Your own earlier replies are part of the conversation; use them when the user refers to them. Reply to the user's latest message, which comes last, after the retrieved notes. Use the notes when they help with a study question, and say so when they do not cover it. If the latest message is a greeting, thanks, or small talk, reply briefly and naturally without summarizing the notes."
)

func stylePrefix(mode string) (string, bool) {
	switch mode {
	case ModeAsk:
		return stylePrefixAsk, true
	case ModeExplain:
		return stylePrefixExplain, true
	case ModeSocratic:
		return stylePrefixSocratic, true
	default:
		return "", false
	}
}

// systemInstructions returns the trusted mode and conversation rules for the
// system message. The user's pre-prompt is sent apart, as ai.Conversation
// Preferences, so it stays below these rules and above the language directive.
func systemInstructions(mode string) (string, bool) {
	prefix, ok := stylePrefix(mode)
	if !ok {
		return "", false
	}
	return prefix + "\n\n" + conversationRules, true
}
