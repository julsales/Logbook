package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"logbook/internal/studytools"
)

func TestChatClient_ProposeWithToolCalling_returnsCandidateAndMetrics(t *testing.T) {
	var request map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			writeJSON(t, w, map[string]any{"models": []any{}})
		case "/api/chat":
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode chat request: %v", err)
			}
			writeJSON(t, w, map[string]any{
				"message": map[string]any{
					"role": "assistant",
					"tool_calls": []any{map[string]any{
						"function": map[string]any{
							"name": "propose_flashcards",
							"arguments": map[string]any{"items": []any{
								map[string]string{"front": "What is ATP?", "back": "Cellular energy currency"},
								map[string]string{"front": "Where is ATP made?", "back": "Mitochondria"},
								map[string]string{"front": "What powers ATP synthase?", "back": "A proton gradient"},
							}},
						},
					}},
				},
				"total_duration": uint64(123), "load_duration": uint64(4),
				"prompt_eval_duration": uint64(56), "eval_duration": uint64(63),
				"prompt_eval_count": 7, "eval_count": 8,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
	got, metrics, err := client.ProposeWithToolCalling(context.Background(), "gemma3:4b", studytools.KindFlashcards, "ATP is made in mitochondria.")
	if err != nil {
		t.Fatalf("ProposeWithToolCalling() error = %v", err)
	}
	if got.Kind != studytools.KindFlashcards || len(got.Items) != 3 {
		t.Fatalf("candidate = %+v, want 3 flashcards", got)
	}
	if metrics.TotalDuration != 123 || metrics.LoadDuration != 4 || metrics.PromptEvalDuration != 56 || metrics.EvalDuration != 63 || metrics.PromptEvalCount != 7 || metrics.EvalCount != 8 {
		t.Fatalf("metrics = %+v", metrics)
	}
	if request["stream"] != false {
		t.Fatalf("stream = %v, want false", request["stream"])
	}
	options, ok := request["options"].(map[string]any)
	if !ok || options["temperature"] != float64(0) {
		t.Fatalf("options = %#v, want temperature 0", request["options"])
	}
	// Same context and keep-alive as text chat, or Ollama reloads the model.
	if options["num_ctx"] != float64(ChatContextTokens) || request["keep_alive"] != ChatKeepAlive {
		t.Fatalf("num_ctx = %v, keep_alive = %v, want %d and %q", options["num_ctx"], request["keep_alive"], ChatContextTokens, ChatKeepAlive)
	}
	tools, ok := request["tools"].([]any)
	if !ok || len(tools) != 2 {
		t.Fatalf("tools = %#v, want two allowlisted tools", request["tools"])
	}
}

func TestChatClient_ProposeWithToolCalling_rejectsUnknownAndMultipleCalls(t *testing.T) {
	tests := []struct {
		name  string
		calls []any
	}{
		{
			name: "unknown tool",
			calls: []any{map[string]any{"function": map[string]any{
				"name": "run_command", "arguments": map[string]any{},
			}}},
		},
		{
			name: "multiple calls",
			calls: []any{
				map[string]any{"function": map[string]any{"name": "propose_flashcards", "arguments": map[string]any{}}},
				map[string]any{"function": map[string]any{"name": "propose_quiz", "arguments": map[string]any{}}},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newStudyToolServer(t, map[string]any{
				"message": map[string]any{"tool_calls": test.calls},
			})
			defer server.Close()
			client := &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
			_, _, err := client.ProposeWithToolCalling(context.Background(), "gemma3:4b", studytools.KindFlashcards, "facts")
			if err == nil {
				t.Fatal("error = nil, want rejection")
			}
			if !errors.Is(err, ErrStudyToolInvalidResponse) {
				t.Fatalf("error = %v, want ErrStudyToolInvalidResponse", err)
			}
		})
	}
}

func TestChatClient_ProposeWithToolCalling_rejectsWrongKindAndExecutableFields(t *testing.T) {
	server := newStudyToolServer(t, map[string]any{
		"message": map[string]any{"tool_calls": []any{map[string]any{
			"function": map[string]any{
				"name": "propose_flashcards",
				"arguments": map[string]any{"items": []any{
					map[string]string{"front": "a", "back": "b", "path": "/tmp/run"},
					map[string]string{"front": "c", "back": "d"},
					map[string]string{"front": "e", "back": "f"},
				}},
			},
		}}},
	})
	defer server.Close()
	client := &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
	_, _, err := client.ProposeWithToolCalling(context.Background(), "gemma3:4b", studytools.KindFlashcards, "facts")
	if !errors.Is(err, ErrStudyToolInvalidResponse) {
		t.Fatalf("error = %v, want ErrStudyToolInvalidResponse", err)
	}
}

func TestChatClient_ProposeWithStructuredOutput_returnsCandidateAndSchema(t *testing.T) {
	var request map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			writeJSON(t, w, map[string]any{"models": []any{}})
		case "/api/chat":
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode chat request: %v", err)
			}
			writeJSON(t, w, map[string]any{
				"message": map[string]any{"content": `{"kind":"quiz","items":[{"prompt":"What is ATP?","answer":"Energy currency"},{"prompt":"Where is ATP made?","answer":"Mitochondria"},{"prompt":"What powers ATP synthase?","answer":"A proton gradient"}]}`},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
	got, _, err := client.ProposeWithStructuredOutput(context.Background(), "gemma3:4b", studytools.KindQuiz, "ATP facts")
	if err != nil {
		t.Fatalf("ProposeWithStructuredOutput() error = %v", err)
	}
	if got.Kind != studytools.KindQuiz || got.Items[0].Prompt != "What is ATP?" {
		t.Fatalf("candidate = %+v", got)
	}
	if request["stream"] != false {
		t.Fatalf("stream = %v, want false", request["stream"])
	}
	if request["format"] == nil {
		t.Fatal("format schema missing")
	}
	format, ok := request["format"].(map[string]any)
	if !ok || format["oneOf"] != nil {
		t.Fatalf("format = %#v, want schema specific to requested quiz kind", request["format"])
	}
	properties, ok := format["properties"].(map[string]any)
	kind, okKind := properties["kind"].(map[string]any)
	if !ok || !okKind || kind["const"] != "quiz" {
		t.Fatalf("format kind = %#v, want const quiz", properties["kind"])
	}
	messages, ok := request["messages"].([]any)
	if !ok || len(messages) < 2 || !strings.Contains(strings.ToLower(messages[1].(map[string]any)["content"].(string)), "quiz") {
		t.Fatalf("messages = %#v, want explicit quiz instruction", request["messages"])
	}
	options, ok := request["options"].(map[string]any)
	if !ok || options["temperature"] != float64(0) {
		t.Fatalf("options = %#v, want temperature 0", request["options"])
	}
	// Same context and keep-alive as text chat, or Ollama reloads the model.
	if options["num_ctx"] != float64(ChatContextTokens) || request["keep_alive"] != ChatKeepAlive {
		t.Fatalf("num_ctx = %v, keep_alive = %v, want %d and %q", options["num_ctx"], request["keep_alive"], ChatContextTokens, ChatKeepAlive)
	}
}

func TestChatClient_StudyToolAdapters_rejectOversizedInputAndResponse(t *testing.T) {
	client := &ChatClient{Host: "127.0.0.1:11434"}
	_, _, err := client.ProposeWithStructuredOutput(context.Background(), "gemma3:4b", studytools.KindQuiz, strings.Repeat("x", studytools.MaxInputBytes+1))
	if !errors.Is(err, studytools.ErrInputTooLarge) {
		t.Fatalf("input error = %v, want ErrInputTooLarge", err)
	}

	server := newStudyToolServer(t, map[string]any{"message": map[string]any{"content": strings.Repeat("x", studytools.MaxPayloadBytes+1)}})
	defer server.Close()
	client.Host = strings.TrimPrefix(server.URL, "http://")
	_, _, err = client.ProposeWithStructuredOutput(context.Background(), "gemma3:4b", studytools.KindQuiz, "facts")
	if !errors.Is(err, ErrStudyToolResponseTooLarge) {
		t.Fatalf("response error = %v, want ErrStudyToolResponseTooLarge", err)
	}
}

func TestChatClient_StudyToolAdapters_preserveDomainValidationCause(t *testing.T) {
	server := newStudyToolServer(t, map[string]any{"message": map[string]any{"content": `{"kind":"quiz","items":[{"prompt":"","answer":"a"},{"prompt":"two","answer":"b"},{"prompt":"three","answer":"c"}]}`}})
	defer server.Close()
	client := &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
	_, _, err := client.ProposeWithStructuredOutput(context.Background(), "gemma3:4b", studytools.KindQuiz, "facts")
	if !errors.Is(err, studytools.ErrEmptyItem) {
		t.Fatalf("error = %v, want errors.Is(ErrEmptyItem)", err)
	}
}

func newStudyToolServer(t *testing.T, chatResponse map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			writeJSON(t, w, map[string]any{"models": []any{}})
		case "/api/chat":
			writeJSON(t, w, chatResponse)
		default:
			http.NotFound(w, r)
		}
	}))
}

func writeJSON(t *testing.T, w http.ResponseWriter, payload any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encode JSON: %v", err)
	}
}
