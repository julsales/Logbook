package ai

import (
	"context"
	"errors"
	"strings"
)

// MaxStructuredDocumentBytes bounds the note text sent with one structured request.
const MaxStructuredDocumentBytes = 64 * 1024

// structuredTemperature leaves some variety, so generating again does not
// repeat the same questions word for word.
const structuredTemperature = 0.3

var (
	ErrStructuredEmptyDocument    = errors.New("structured request document is empty")
	ErrStructuredDocumentTooLarge = errors.New("structured request document is too large")
	ErrStructuredNoSchema         = errors.New("structured request has no schema")
)

// CompleteStructured asks native Ollama /api/chat for one reply constrained by
// schema (the request's format) and returns the reply text as it came. The
// caller cleans and validates it: the model output is untrusted. Only
// aggregate metrics are logged, never the instructions, document or reply.
func (c *ChatClient) CompleteStructured(ctx context.Context, modelID, instructions, document string, schema map[string]any) (string, error) {
	if err := ValidateModelID(modelID); err != nil {
		return "", err
	}
	if _, ok := catalogEntry(modelID); !ok {
		return "", ErrUnknownModel
	}
	if strings.TrimSpace(document) == "" {
		return "", ErrStructuredEmptyDocument
	}
	if len(document) > MaxStructuredDocumentBytes {
		return "", ErrStructuredDocumentTooLarge
	}
	if len(schema) == 0 {
		return "", ErrStructuredNoSchema
	}
	prompt, err := c.requestSystemPrompt()
	if err != nil {
		return "", err
	}
	noThink := false
	payload := studyToolChatRequest{
		Model:     modelID,
		Messages:  studyToolMessages(instructions, document, prompt),
		Stream:    false,
		Format:    schema,
		Think:     &noThink,
		Options:   studyToolOptions{Temperature: structuredTemperature, NumCtx: c.contextTokens(modelID)},
		KeepAlive: ChatKeepAlive,
	}
	response, _, err := c.doStudyToolRequest(ctx, modelID, "structured_quiz", payload)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(response.Message.Content) == "" {
		return "", ErrStudyToolInvalidResponse
	}
	return response.Message.Content, nil
}
