package ai

import (
	"errors"
	"strings"
)

const EmbedModel = "nomic-embed-text"

var (
	ErrUnknownModel = errors.New("unknown model id")
)

var allowedChatModels = []string{
	"gemma3:4b",
	"llama3.2:3b",
	"mistral:7b",
	"llama3.1:8b",
}

var allowedModelIDs map[string]struct{}

func init() {
	allowedModelIDs = make(map[string]struct{}, len(allowedChatModels)+1)
	for _, id := range allowedChatModels {
		allowedModelIDs[id] = struct{}{}
	}
	allowedModelIDs[EmbedModel] = struct{}{}
}

// AllowedChatModels returns the official Ollama chat model allowlist.
func AllowedChatModels() []string {
	out := make([]string, len(allowedChatModels))
	copy(out, allowedChatModels)
	return out
}

// ValidateModelID reports whether id is an allowlisted chat or embed model.
func ValidateModelID(id string) error {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return ErrUnknownModel
	}
	if isRejectedModelID(trimmed) {
		return ErrUnknownModel
	}
	if _, ok := allowedModelIDs[trimmed]; !ok {
		return ErrUnknownModel
	}
	return nil
}

func isRejectedModelID(id string) bool {
	reject := []string{"://", ".gguf", "http", "https", "file:"}
	for _, token := range reject {
		if strings.Contains(id, token) {
			return true
		}
	}
	return false
}
