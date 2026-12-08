package generalchat

import (
	"strings"
	"testing"
)

// Julia's chat: after "sim" the model said "vamos começar com a Batalha de
// Estalingrado" and stopped, "começa" got "Começa! Let's talk about...", and
// "fala ai" was taken for a greeting. Every mode tells the model that a short
// reply to its offer accepts it and that it must give the content now.
func TestSystemInstructions_tellTheModelToDeliverWhatTheUserAccepted(t *testing.T) {
	for _, mode := range []string{ModeAsk, ModeExplain, ModeSocratic} {
		system, ok := systemInstructions(mode)
		if !ok {
			t.Fatalf("systemInstructions(%q) not found", mode)
		}
		for _, want := range []string{
			"accepts what you offered",
			"instead of announcing it",
			"not a greeting",
		} {
			if !strings.Contains(system, want) {
				t.Fatalf("systemInstructions(%q) lacks %q:\n%s", mode, want, system)
			}
		}
	}
}
