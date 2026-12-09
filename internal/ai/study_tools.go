package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"logbook/internal/studytools"
)

const maxStudyToolsResponseBytes = 256 * 1024

var (
	ErrStudyToolInvalidResponse  = errors.New("invalid Ollama study-tool response")
	ErrStudyToolResponseTooLarge = errors.New("Ollama study-tool response is too large")
)

// Metrics contains only aggregate Ollama response telemetry. It deliberately
// does not retain prompts, note text, generated content, or tool arguments.
type Metrics struct {
	ElapsedDuration    time.Duration `json:"elapsed_duration"`
	TotalDuration      time.Duration `json:"total_duration"`
	LoadDuration       time.Duration `json:"load_duration"`
	PromptEvalDuration time.Duration `json:"prompt_eval_duration"`
	EvalDuration       time.Duration `json:"eval_duration"`
	PromptEvalCount    int           `json:"prompt_eval_count"`
	EvalCount          int           `json:"eval_count"`
}

type studyToolChatRequest struct {
	Model    string                  `json:"model"`
	Messages []chatCompletionMessage `json:"messages"`
	Stream   bool                    `json:"stream"`
	Tools    []studyToolDefinition   `json:"tools,omitempty"`
	Format   any                     `json:"format,omitempty"`
	Options  studyToolOptions        `json:"options"`
	// Think, when set, turns reasoning on or off.
	Think *bool `json:"think,omitempty"`
	// KeepAlive and NumCtx match text chat, so switching between chat and study
	// tools neither reloads the model nor shortens how long it stays loaded.
	KeepAlive string `json:"keep_alive,omitempty"`
}

type studyToolOptions struct {
	Temperature float64 `json:"temperature"`
	NumCtx      int     `json:"num_ctx"`
	NumPredict  int     `json:"num_predict,omitempty"`
}

type studyToolDefinition struct {
	Type     string                  `json:"type"`
	Function studyToolFunctionSchema `json:"function"`
}

type studyToolFunctionSchema struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type studyToolChatResponse struct {
	Message struct {
		Content   string `json:"content"`
		Thinking  string `json:"thinking"`
		ToolCalls []struct {
			Function struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls"`
	} `json:"message"`
	TotalDuration      uint64 `json:"total_duration"`
	LoadDuration       uint64 `json:"load_duration"`
	PromptEvalDuration uint64 `json:"prompt_eval_duration"`
	EvalDuration       uint64 `json:"eval_duration"`
	PromptEvalCount    int    `json:"prompt_eval_count"`
	EvalCount          int    `json:"eval_count"`
}

// ProposeWithToolCalling asks native Ollama /api/chat to make one allowlisted
// study-tool call and translates that call into the shared typed candidate.
func (c *ChatClient) ProposeWithToolCalling(ctx context.Context, modelID string, kind studytools.Kind, document string) (studytools.Candidate, Metrics, error) {
	if err := validateStudyToolInput(modelID, kind, document); err != nil {
		return studytools.Candidate{}, Metrics{}, err
	}

	prompt, err := c.requestSystemPrompt()
	if err != nil {
		return studytools.Candidate{}, Metrics{}, err
	}
	toolName := studyToolName(kind)
	payload := studyToolChatRequest{
		Model: modelID,
		Messages: studyToolMessages(
			"Create exactly one typed study proposal by calling the provided "+toolName+" function. Do not answer with prose.",
			document, prompt,
		),
		Stream:    false,
		Tools:     studyToolDefinitions(),
		Options:   studyToolOptions{Temperature: 0, NumCtx: c.contextTokens(modelID)},
		KeepAlive: ChatKeepAlive,
	}

	response, metrics, err := c.doStudyToolRequest(ctx, modelID, "tool_calling", payload)
	if err != nil {
		return studytools.Candidate{}, metrics, err
	}
	if len(response.Message.ToolCalls) != 1 {
		return studytools.Candidate{}, metrics, ErrStudyToolInvalidResponse
	}
	call := response.Message.ToolCalls[0].Function
	if call.Name != toolName {
		return studytools.Candidate{}, metrics, ErrStudyToolInvalidResponse
	}

	var arguments struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := decodeStudyToolJSON(call.Arguments, &arguments); err != nil {
		return studytools.Candidate{}, metrics, ErrStudyToolInvalidResponse
	}
	items := make([]studytools.Item, len(arguments.Items))
	for i, encoded := range arguments.Items {
		if err := decodeStudyToolJSON(encoded, &items[i]); err != nil {
			return studytools.Candidate{}, metrics, ErrStudyToolInvalidResponse
		}
	}
	candidatePayload, err := json.Marshal(struct {
		Kind  studytools.Kind   `json:"kind"`
		Items []studytools.Item `json:"items"`
	}{Kind: kind, Items: items})
	if err != nil {
		return studytools.Candidate{}, metrics, ErrStudyToolInvalidResponse
	}
	candidate, err := studytools.DecodeCandidate(candidatePayload)
	if err != nil {
		return candidate, metrics, fmt.Errorf("%w: %w", ErrStudyToolInvalidResponse, err)
	}
	return candidate, metrics, nil
}

// ProposeWithStructuredOutput asks native Ollama /api/chat for one JSON
// Schema-constrained response and translates its content into the shared
// typed candidate.
func (c *ChatClient) ProposeWithStructuredOutput(ctx context.Context, modelID string, kind studytools.Kind, document string) (studytools.Candidate, Metrics, error) {
	if err := validateStudyToolInput(modelID, kind, document); err != nil {
		return studytools.Candidate{}, Metrics{}, err
	}

	prompt, err := c.requestSystemPrompt()
	if err != nil {
		return studytools.Candidate{}, Metrics{}, err
	}
	payload := studyToolChatRequest{
		Model: modelID,
		Messages: studyToolMessages(
			fmt.Sprintf("Return exactly one typed %s study proposal as JSON matching the provided schema. The kind field must be %q. Do not include prose.", kind, kind),
			document, prompt,
		),
		Stream:    false,
		Format:    studyCandidateSchema(kind),
		Options:   studyToolOptions{Temperature: 0, NumCtx: c.contextTokens(modelID)},
		KeepAlive: ChatKeepAlive,
	}
	response, metrics, err := c.doStudyToolRequest(ctx, modelID, "structured_output", payload)
	if err != nil {
		return studytools.Candidate{}, metrics, err
	}
	if strings.TrimSpace(response.Message.Content) == "" {
		return studytools.Candidate{}, metrics, ErrStudyToolInvalidResponse
	}
	if len([]byte(response.Message.Content)) > studytools.MaxPayloadBytes {
		return studytools.Candidate{}, metrics, ErrStudyToolResponseTooLarge
	}
	candidate, err := studytools.DecodeCandidate([]byte(response.Message.Content))
	if err != nil {
		return candidate, metrics, fmt.Errorf("%w: %w", ErrStudyToolInvalidResponse, err)
	}
	if candidate.Kind != kind {
		return candidate, metrics, ErrStudyToolInvalidResponse
	}
	return candidate, metrics, nil
}

func validateStudyToolInput(modelID string, kind studytools.Kind, document string) error {
	if err := ValidateModelID(modelID); err != nil {
		return err
	}
	if _, ok := catalogEntry(modelID); !ok {
		return ErrUnknownModel
	}
	if kind != studytools.KindFlashcards && kind != studytools.KindQuiz {
		return studytools.ErrUnknownKind
	}
	return studytools.ValidateInput(document)
}

func studyToolMessages(instructions, document, prompt string) []chatCompletionMessage {
	return []chatCompletionMessage{
		{Role: "system", Content: prompt},
		{Role: "user", Content: buildUserContent(instructions, document)},
	}
}

func studyToolName(kind studytools.Kind) string {
	if kind == studytools.KindQuiz {
		return "propose_quiz"
	}
	return "propose_flashcards"
}

func studyToolDefinitions() []studyToolDefinition {
	return []studyToolDefinition{
		{
			Type: "function",
			Function: studyToolFunctionSchema{
				Name:        "propose_flashcards",
				Description: "Propose 3 to 10 flashcards for the referenced note.",
				Parameters: studyToolParameters(
					map[string]any{
						"front": map[string]any{"type": "string"},
						"back":  map[string]any{"type": "string"},
					},
					[]string{"front", "back"},
				),
			},
		},
		{
			Type: "function",
			Function: studyToolFunctionSchema{
				Name:        "propose_quiz",
				Description: "Propose 3 to 10 quiz questions for the referenced note.",
				Parameters: studyToolParameters(
					map[string]any{
						"prompt": map[string]any{"type": "string"},
						"answer": map[string]any{"type": "string"},
					},
					[]string{"prompt", "answer"},
				),
			},
		},
	}
}

func studyToolParameters(properties map[string]any, required []string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"items": map[string]any{"type": "array", "minItems": studytools.MinItems, "maxItems": studytools.MaxItems, "items": map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}}},
		"required":             []string{"items"},
		"additionalProperties": false,
	}
}

func studyCandidateSchema(kind studytools.Kind) map[string]any {
	if kind == studytools.KindQuiz {
		return studyCandidateBranch("quiz", map[string]any{"prompt": map[string]any{"type": "string"}, "answer": map[string]any{"type": "string"}}, []string{"prompt", "answer"})
	}
	return studyCandidateBranch("flashcards", map[string]any{"front": map[string]any{"type": "string"}, "back": map[string]any{"type": "string"}}, []string{"front", "back"})
}

func studyCandidateBranch(kind string, itemProperties map[string]any, required []string) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"kind":  map[string]any{"const": kind},
			"items": map[string]any{"type": "array", "minItems": studytools.MinItems, "maxItems": studytools.MaxItems, "items": map[string]any{"type": "object", "properties": itemProperties, "required": required, "additionalProperties": false}},
		},
		"required":             []string{"kind", "items"},
		"additionalProperties": false,
	}
}

func (c *ChatClient) doStudyToolRequest(ctx context.Context, modelID, approach string, payload studyToolChatRequest) (studyToolChatResponse, Metrics, error) {
	var zero studyToolChatResponse
	var metrics Metrics
	started := time.Now()
	host := c.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		return zero, metrics, err
	}
	chatURL, err := nativeChatURL(host)
	if err != nil {
		return zero, metrics, err
	}
	healthURL, err := healthCheckURL(host, "")
	if err != nil {
		return zero, metrics, err
	}
	httpClient, cleanup := c.httpClientWithoutRedirects()
	defer cleanup()
	if err := checkOllamaHealth(ctx, httpClient, healthURL); err != nil {
		return zero, metrics, sanitizedChatError("ollama preflight", err)
	}
	c.Used.add(modelID)
	body, err := json.Marshal(payload)
	if err != nil {
		return zero, metrics, ErrStudyToolInvalidResponse
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, chatURL, bytes.NewReader(body))
	if err != nil {
		return zero, metrics, sanitizedChatError("study tool request", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.logger() != nil {
		c.logger().Info("study tool request started", "model", modelID, "approach", approach)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return zero, metrics, sanitizedChatError("study tool request", err)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, maxStudyToolsResponseBytes+1))
	if err != nil {
		return zero, metrics, sanitizedChatError("study tool response", err)
	}
	if len(responseBody) > maxStudyToolsResponseBytes {
		return zero, metrics, ErrStudyToolResponseTooLarge
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return zero, metrics, ErrStudyToolInvalidResponse
	}
	var parsed studyToolChatResponse
	if err := json.Unmarshal(responseBody, &parsed); err != nil {
		return zero, metrics, ErrStudyToolInvalidResponse
	}
	metrics = studyToolMetrics(parsed)
	metrics.ElapsedDuration = time.Since(started)
	if c.logger() != nil {
		c.logger().Info("study tool request finished", "model", modelID, "approach", approach, "status", resp.StatusCode, "elapsed_duration", metrics.ElapsedDuration, "total_duration", metrics.TotalDuration, "prompt_eval_count", metrics.PromptEvalCount, "eval_count", metrics.EvalCount)
	}
	return parsed, metrics, nil
}

func decodeStudyToolJSON(payload []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func studyToolMetrics(response studyToolChatResponse) Metrics {
	return Metrics{
		TotalDuration:      time.Duration(response.TotalDuration),
		LoadDuration:       time.Duration(response.LoadDuration),
		PromptEvalDuration: time.Duration(response.PromptEvalDuration),
		EvalDuration:       time.Duration(response.EvalDuration),
		PromptEvalCount:    response.PromptEvalCount,
		EvalCount:          response.EvalCount,
	}
}

func nativeChatURL(host string) (string, error) {
	if err := validateHost(host); err != nil {
		return "", err
	}
	_, port, err := net.SplitHostPort(host)
	if err != nil {
		return "", err
	}
	return "http://127.0.0.1:" + port + "/api/chat", nil
}
