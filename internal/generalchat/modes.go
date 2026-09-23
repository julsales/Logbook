package generalchat

const (
	ModeAsk      = "ask"
	ModeExplain  = "explain"
	ModeSocratic = "socratic"
)

const (
	stylePrefixAsk      = "Answer the user's question using only the retrieved source document."
	stylePrefixExplain  = "Teach the material from the retrieved sources in a clear explanatory style."
	stylePrefixSocratic = "Ask one Socratic question at a time based on the retrieved sources. Do not lecture."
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

func buildInstructions(mode, message, preprompt string) (string, bool) {
	prefix, ok := stylePrefix(mode)
	if !ok {
		return "", false
	}
	if preprompt == "" {
		return prefix + "\n\n" + message, true
	}
	return prefix + "\n\n" + preprompt + "\n\n" + message, true
}
