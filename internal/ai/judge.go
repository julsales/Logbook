package ai

import (
	"context"
	"strings"
)

// judgeMaxTokens bounds one judge answer, as in the training run.
const judgeMaxTokens = 8000

// CompleteJudge asks a local model to check generated content: the system and
// user messages are sent as given (no output language directive, which would
// change what the judge was measured with), with temperature 0, no thinking
// and the reply constrained by schema. Only aggregate metrics are logged.
func (c *ChatClient) CompleteJudge(ctx context.Context, modelID, system, user string, schema map[string]any) (string, error) {
	if err := ValidateModelID(modelID); err != nil {
		return "", err
	}
	think := false
	payload := studyToolChatRequest{
		Model:     modelID,
		Messages:  []chatCompletionMessage{{Role: "system", Content: system}, {Role: "user", Content: user}},
		Stream:    false,
		Think:     &think,
		Format:    schema,
		Options:   studyToolOptions{Temperature: 0, NumCtx: c.contextTokens(modelID), NumPredict: judgeMaxTokens},
		KeepAlive: ChatKeepAlive,
	}
	response, _, err := c.doStudyToolRequest(ctx, modelID, "judge", payload)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(response.Message.Content) == "" {
		return "", ErrStudyToolInvalidResponse
	}
	return response.Message.Content, nil
}

// UnloadModel asks Ollama to free modelID now (keep_alive 0).
func (c *ChatClient) UnloadModel(ctx context.Context, modelID string) error {
	host := c.Host
	if host == "" {
		host = DefaultHost
	}
	tagsURL, err := healthCheckURL(host, "")
	if err != nil {
		return err
	}
	client, cleanup := c.httpClientWithoutRedirects()
	defer cleanup()
	return unloadModel(ctx, client, tagsURL, modelID)
}
