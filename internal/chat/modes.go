package chat

const (
	ModeAsk      = "ask"
	ModeExplain  = "explain"
	ModeSocratic = "socratic"
)

const (
	stylePrefixAsk      = "Answer the user's question directly using only the provided note document."
	stylePrefixExplain  = "Teach the material from the note document in a clear explanatory style."
	stylePrefixSocratic = "Ask one Socratic question at a time based on the note document. Do not lecture."

	// conversationRules go in the system message with the mode style, as in
	// the general chat (ADR 0037): small models told not to answer earlier
	// questions again read it as "ignore earlier turns" and forget the user's
	// name and instructions.
	conversationRules = "You are chatting with the user about one of their notes. This is one ongoing conversation: remember what the user told you in earlier turns, such as their name, preferences, and instructions about how to answer, and keep following them. Your own earlier replies are part of the conversation; use them when the user refers to them. Reply to the user's latest message, which comes last, after the note document. Use the note when it helps with a study question, and say so when it does not cover it. If the latest message is a greeting, thanks, or small talk, reply briefly and naturally without summarizing the note."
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

func BuildInstructions(mode, message string) (string, bool) {
	return buildInstructionsWithPreprompt(mode, message, "")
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
