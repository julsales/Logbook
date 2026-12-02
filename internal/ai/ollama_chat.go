package ai

import (
	"fmt"
	"net/url"
)

const (
	// ChatContextTokens is the context window requested for text chat. Ollama's
	// default (2048 or 4096 tokens, depending on version and VRAM) is smaller
	// than a general-chat prompt with retrieved notes and history, and Ollama
	// then drops the start of the prompt: the system prompt, the language
	// directive and the task instructions.
	ChatContextTokens = 8192
	// ChatKeepAlive keeps the chat model loaded between study turns, so a
	// follow-up neither reloads the model nor loses its prompt cache.
	ChatKeepAlive = "30m"
)

// ollamaChatRequest is the native /api/chat request. Only the native API
// accepts per-request options such as num_ctx; the OpenAI-compatible endpoint
// always runs with the server default.
type ollamaChatRequest struct {
	Model     string                  `json:"model"`
	Messages  []chatCompletionMessage `json:"messages"`
	Stream    bool                    `json:"stream"`
	KeepAlive string                  `json:"keep_alive,omitempty"`
	Options   ollamaChatOptions       `json:"options"`
}

type ollamaChatOptions struct {
	NumCtx int `json:"num_ctx"`
}

type ollamaChatChunk struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	Done  bool   `json:"done"`
	Error string `json:"error,omitempty"`
}

// ollamaChatURL derives the native chat endpoint from the validated
// completions URL, so both stay on the same loopback host and port.
func ollamaChatURL(completionsURL string) (string, error) {
	parsed, err := url.Parse(completionsURL)
	if err != nil {
		return "", fmt.Errorf("invalid completions URL: %w", err)
	}
	parsed.Path = "/api/chat"
	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String(), nil
}
