package ai

import "slices"

// Hardware describes injected VRAM/RAM capacity in gigabytes.
// VRAMGB of 0 means CPU-only inference.
type Hardware struct {
	VRAMGB float64
	RAMGB  float64
}

// Recommendation is the hardware-aware model selection result.
type Recommendation struct {
	ChatModel     string
	AlternateChat []string
	EmbedModel    string
	Compatible    []string
}

// Recommend selects an official chat model from injected VRAM and RAM capacity.
func Recommend(h Hardware) Recommendation {
	compatible := compatibleForHardware(h)
	chat, alternate := selectChat(classifyVRAM(h.VRAMGB), compatible)

	return Recommendation{
		ChatModel:     chat,
		AlternateChat: alternate,
		EmbedModel:    EmbedModel,
		Compatible:    compatible,
	}
}

type hardwareTier int

const (
	tierCPU hardwareTier = iota
	tier4GB
	tier6GB
	tier8GBPlus
)

func classifyVRAM(vramGB float64) hardwareTier {
	switch {
	case vramGB == 0:
		return tierCPU
	case vramGB < 6:
		return tier4GB
	case vramGB < 8:
		return tier6GB
	default:
		return tier8GBPlus
	}
}

func (t hardwareTier) chatAndAlternate() (chat string, alternate []string) {
	switch t {
	case tierCPU:
		return "llama3.2:3b", nil
	case tier4GB:
		return "gemma3:4b", nil
	case tier6GB:
		return "gemma3:4b", []string{"llama3.2:3b"}
	default:
		return "mistral:7b", []string{"llama3.1:8b"}
	}
}

func compatibleChatModels(t hardwareTier) []string {
	switch t {
	case tierCPU:
		return []string{"llama3.2:3b"}
	case tier4GB:
		return []string{"gemma3:4b"}
	case tier6GB:
		return []string{"gemma3:4b", "llama3.2:3b"}
	default:
		return []string{"gemma3:4b", "llama3.2:3b", "mistral:7b", "llama3.1:8b"}
	}
}

func compatibleForHardware(h Hardware) []string {
	tier := classifyVRAM(h.VRAMGB)
	for t := tier; t >= tierCPU; t-- {
		fitted := filterByRAM(compatibleChatModels(t), h.RAMGB)
		if len(fitted) > 0 {
			return fitted
		}
	}
	return []string{"llama3.2:3b"}
}

func filterByRAM(ids []string, ramGB float64) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if ramGB >= minRAMGB(id) {
			out = append(out, id)
		}
	}
	return out
}

func minRAMGB(modelID string) float64 {
	switch modelID {
	case "mistral:7b", "llama3.1:8b":
		return 16
	case "gemma3:4b":
		return 8
	case "llama3.2:3b":
		return 4
	default:
		return 8
	}
}

func selectChat(tier hardwareTier, compatible []string) (string, []string) {
	preferred, preferredAlt := tier.chatAndAlternate()
	if slices.Contains(compatible, preferred) {
		return preferred, intersectIDs(preferredAlt, compatible)
	}

	order := []string{"mistral:7b", "llama3.1:8b", "gemma3:4b", "llama3.2:3b"}
	var chat string
	var alternate []string
	for _, id := range order {
		if !slices.Contains(compatible, id) {
			continue
		}
		if chat == "" {
			chat = id
			continue
		}
		alternate = append(alternate, id)
		break
	}
	return chat, alternate
}

func intersectIDs(ids, allowed []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if slices.Contains(allowed, id) {
			out = append(out, id)
		}
	}
	return out
}
