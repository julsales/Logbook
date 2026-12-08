package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// judgeServer records every /api/chat request and answers content.
func judgeServer(t *testing.T, content string, requests *[]map[string]any) *ChatClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			writeJSON(t, w, map[string]any{"models": []any{}})
		case "/api/chat":
			var request map[string]any
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode chat request: %v", err)
			}
			*requests = append(*requests, request)
			writeJSON(t, w, map[string]any{"message": map[string]any{"content": content}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return &ChatClient{Host: strings.TrimPrefix(server.URL, "http://"), Used: &UsedModels{}}
}

func TestChatClient_CompleteJudge_sendsTheMessagesAsGivenWithoutSamplingOrThinking(t *testing.T) {
	var requests []map[string]any
	client := judgeServer(t, `{"ok":true}`, &requests)
	// The chat's language directive must not reach the judge.
	client.OutputLanguage = func() (string, error) { return "en", nil }

	got, err := client.CompleteJudge(context.Background(), "qwen3:14b", "system as given", "user as given", map[string]any{"type": "object"})
	if err != nil || got != `{"ok":true}` {
		t.Fatalf("CompleteJudge() = %q, %v", got, err)
	}
	request := requests[0]
	options := request["options"].(map[string]any)
	if request["think"] != false || request["stream"] != false || options["temperature"] != float64(0) || options["num_predict"] != float64(8000) || options["num_ctx"] != float64(MinContextTokens) {
		t.Fatalf("request = %#v", request)
	}
	messages := request["messages"].([]any)
	if len(messages) != 2 || messages[0].(map[string]any)["content"] != "system as given" || messages[1].(map[string]any)["content"] != "user as given" {
		t.Fatalf("messages = %#v", messages)
	}
	if used := client.Used.List(); len(used) != 1 || used[0] != "qwen3:14b" {
		t.Fatalf("used = %v, want the judge recorded for unload on close", used)
	}
}

func TestChatClient_CompleteJudge_rejectsAnUnknownModelAndAnEmptyReply(t *testing.T) {
	var requests []map[string]any
	client := judgeServer(t, "  ", &requests)
	if _, err := client.CompleteJudge(context.Background(), "other:7b", "s", "u", nil); !errors.Is(err, ErrUnknownModel) {
		t.Fatalf("unknown model error = %v", err)
	}
	if _, err := client.CompleteJudge(context.Background(), "qwen3:14b", "s", "u", nil); err == nil {
		t.Fatal("empty reply accepted")
	}
}

func TestChatClient_UnloadModel_sendsKeepAliveZero(t *testing.T) {
	var requests []map[string]any
	client := judgeServer(t, "", &requests)
	if err := client.UnloadModel(context.Background(), "llama3.1:8b"); err != nil {
		t.Fatalf("UnloadModel() error = %v", err)
	}
	if len(requests) != 1 || requests[0]["model"] != "llama3.1:8b" || requests[0]["keep_alive"] != float64(0) {
		t.Fatalf("requests = %#v", requests)
	}
}
