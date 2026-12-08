package generalchat

const (
	ModeAsk      = "ask"
	ModeExplain  = "explain"
	ModeSocratic = "socratic"
)

const (
	stylePrefixAsk      = "Answer study questions using only the retrieved notes that relate to them."
	stylePrefixExplain  = "Teach the material from the retrieved sources in a clear explanatory style."
	stylePrefixSocratic = "Ask one Socratic question at a time based on the retrieved sources. Do not lecture."

	// conversationRules go in the system message with the mode style. Small
	// models given a rule against answering earlier questions again read it as
	// "ignore earlier turns" and forgot the user's name, their own replies and
	// instructions such as "answer in one sentence".
	conversationRules = "You are chatting with the user. This is one ongoing conversation: remember what the user told you in earlier turns, such as their name, preferences, and instructions about how to answer, and keep following them. Your own earlier replies are part of the conversation; use them when the user refers to them. Reply to the user's latest message. " +
		// Retrieved notes are search results: several sources, some unrelated.
		"The notes are search results for the latest message: there may be several, from different sources, and some may be unrelated. Use only the ones that help and ignore the rest without commenting on them. Each note is independent: never connect or combine facts from different notes unless the user asks about that connection or the notes themselves state it. When you use a note, name it by its title instead of saying \"the note\". Say so when the notes do not cover a study question. " +
		// Questions about the conversation itself are answered from it.
		"When the latest message is about the conversation itself, such as asking if you are sure, what the user asked, or a short yes/no follow-up, answer from the conversation, not from the notes. " +
		// Small models announced an accepted topic ("let's start with X") and
		// stopped, and took "go on" for a greeting.
		"A short message right after you offered something, such as yes, go on, start or tell me, accepts what you offered and is not a greeting: give that content in this reply instead of announcing it. A short message right after you asked a question is the user's answer to it. " +
		"If the latest message is a greeting, thanks, or small talk, reply briefly and naturally without summarizing the notes."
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
