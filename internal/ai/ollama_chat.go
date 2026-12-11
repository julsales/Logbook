package ai

import (
	"encoding/json"
	"fmt"
	"net/url"
)

const (
	// ChatKeepAlive keeps the chat model loaded between study turns, so a
	// follow-up neither reloads the model nor loses its prompt cache.
	ChatKeepAlive = "30m"
)

// contextTokens is the num_ctx sent for modelID. Ollama's default (4096
// tokens, or 2048 on older versions) is smaller than a general-chat prompt
// with notes and history, and Ollama then drops the start of the prompt: the
// system prompt, the language directive and the instructions. Every request
// to one model must send the same value, or Ollama reloads the model.
func (c *ChatClient) contextTokens(modelID string) int {
	if c == nil || c.ContextTokens == nil {
		return MinContextTokens
	}
	if tokens := c.ContextTokens(modelID); tokens >= MinContextTokens {
		return tokens
	}
	return MinContextTokens
}

// ollamaChatRequest is the native /api/chat request. Only the native API
// accepts per-request options such as num_ctx; the OpenAI-compatible endpoint
// always runs with the server default.
type ollamaChatRequest struct {
	Model     string                  `json:"model"`
	Messages  []chatCompletionMessage `json:"messages"`
	Stream    bool                    `json:"stream"`
	KeepAlive string                  `json:"keep_alive,omitempty"`
	Options   ollamaChatOptions       `json:"options"`
	Format    json.RawMessage         `json:"format,omitempty"`
	Think     *bool                   `json:"think,omitempty"`
}

type ollamaChatOptions struct {
	NumCtx        int     `json:"num_ctx"`
	RepeatPenalty float64 `json:"repeat_penalty,omitempty"`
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
