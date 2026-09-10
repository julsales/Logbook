package chat

const (
	ModeAsk      = "ask"
	ModeExplain  = "explain"
	ModeSocratic = "socratic"
)

const (
	stylePrefixAsk = "Answer the user's question directly using only the provided note document."
	stylePrefixExplain = "Teach the material from the note document in a clear explanatory style."
	stylePrefixSocratic = "Ask one Socratic question at a time based on the note document. Do not lecture."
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

func buildInstructions(mode, message string) (string, bool) {
	prefix, ok := stylePrefix(mode)
	if !ok {
		return "", false
	}
	return prefix + "\n\n" + message, true
}
