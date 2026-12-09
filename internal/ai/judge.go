package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	// JudgeContextTokens is the window of a judge that does not reason: it
	// reads one question, and a larger window costs memory.
	JudgeContextTokens = MinContextTokens
	// ReasoningJudgeContextTokens leaves room for the reasoning and the answer
	// beside the question.
	ReasoningJudgeContextTokens = 2 * MinContextTokens
	// judgeMaxTokens bounds one judge answer, reasoning included, as in the
	// training run. Compact blind judges like gemma4:e4b use a tighter budget
	// so thinking stays fast on modest hardware.
	judgeMaxTokens      = 8000
	compactJudgeMaxToks = 3072
	// unloadPoll is how often UnloadModel looks whether the model is gone.
	unloadPoll = 100 * time.Millisecond
)

// ErrStillLoaded means a model stayed in memory after it was asked to unload,
// as when another request keeps it busy.
var ErrStillLoaded = errors.New("model is still loaded")

// ErrNoReasoning means a judge asked to reason answered without doing so, as
// an Ollama that drops reasoning under a reply schema would. Such a verdict is
// not the one the classifier was trained on.
var ErrNoReasoning = errors.New("the judge model did not reason; update Ollama")

// CompleteJudge asks a local model to check generated content: the system and
// user messages are sent as given (no output language directive, which would
// change what the judge was measured with), with temperature 0, reasoning on or
// off as the classifier was trained, and the reply constrained by schema, sent
// as written because the model answers the fields in that order. It returns the
// answer without the reasoning. Only aggregate metrics are logged.
func (c *ChatClient) CompleteJudge(ctx context.Context, modelID, system, user string, schema json.RawMessage, think bool) (string, error) {
	if err := ValidateModelID(modelID); err != nil {
		return "", err
	}
	window := JudgeContextTokens
	if think {
		window = ReasoningJudgeContextTokens
	}
	maxTokens := judgeMaxTokens
	if strings.HasPrefix(modelID, "gemma4") {
		maxTokens = compactJudgeMaxToks
	}
	payload := studyToolChatRequest{
		Model:     modelID,
		Messages:  []chatCompletionMessage{{Role: "system", Content: system}, {Role: "user", Content: user}},
		Stream:    false,
		Think:     &think,
		Format:    schema,
		Options:   studyToolOptions{Temperature: 0, NumCtx: window, NumPredict: maxTokens},
		KeepAlive: ChatKeepAlive,
	}
	response, _, err := c.doStudyToolRequest(ctx, modelID, "judge", payload)
	if err != nil {
		return "", err
	}
	answer, reasoned := response.Message.Content, strings.TrimSpace(response.Message.Thinking) != ""
	// Older versions leave the reasoning inside the content.
	if _, after, found := strings.Cut(answer, "</think>"); found {
		answer, reasoned = strings.TrimSpace(after), true
	}
	if strings.TrimSpace(answer) == "" {
		return "", ErrStudyToolInvalidResponse
	}
	if think && !reasoned {
		return "", ErrNoReasoning
	}
	return answer, nil
}

// UnloadModel frees modelID (keep_alive 0) and returns once Ollama no longer
// lists it as loaded, so the next model never shares the memory with it. A
// model that is not loaded is left alone.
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
	loaded, err := isLoaded(ctx, client, tagsURL, modelID)
	if err != nil || !loaded {
		return err
	}
	if err := unloadModel(ctx, client, tagsURL, modelID); err != nil {
		return err
	}
	for {
		loaded, err := isLoaded(ctx, client, tagsURL, modelID)
		if ctx.Err() != nil {
			return fmt.Errorf("%s: %w", modelID, ErrStillLoaded)
		}
		if err != nil || !loaded {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s: %w", modelID, ErrStillLoaded)
		case <-time.After(unloadPoll):
		}
	}
}

// isLoaded asks /api/ps whether modelID is in memory.
func isLoaded(ctx context.Context, client *http.Client, tagsURL, modelID string) (bool, error) {
	target, err := validateLocalHTTPPath(strings.Replace(tagsURL, "/api/tags", "/api/ps", 1), "/api/ps")
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return false, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, sanitizedChatError("list loaded models", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("list loaded models: status %d", resp.StatusCode)
	}
	var listed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxStudyToolsResponseBytes)).Decode(&listed); err != nil {
		return false, fmt.Errorf("list loaded models: invalid reply")
	}
	names := make([]string, len(listed.Models))
	for i, m := range listed.Models {
		names[i] = m.Name
	}
	return slices.Contains(names, modelID) || slices.Contains(names, modelID+":latest"), nil
}
