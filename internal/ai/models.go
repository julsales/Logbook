package ai

import (
	"errors"
	"strings"
)

const EmbedModel = "nomic-embed-text"

var (
	ErrUnknownModel = errors.New("unknown model id")
)

var allowedModelIDs map[string]struct{}

func init() {
	allowedModelIDs = make(map[string]struct{}, len(chatCatalog)+1)
	for _, entry := range chatCatalog {
		allowedModelIDs[entry.ID] = struct{}{}
	}
	allowedModelIDs[EmbedModel] = struct{}{}
}

// AllowedChatModels returns official Ollama chat IDs from the hardware catalog.
func AllowedChatModels() []string {
	entries := ChatCatalog()
	sortCatalog(entries)
	return idsOf(entries)
}

// AllowModel adds an auxiliary model, such as a predictive model of the ML
// track, to the allowlist so it can be pulled and used. It does not join the
// chat catalog. Call it during startup, before any request uses the allowlist.
func AllowModel(id string) error {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" || trimmed != id || isRejectedModelID(trimmed) {
		return ErrUnknownModel
	}
	allowedModelIDs[trimmed] = struct{}{}
	return nil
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
