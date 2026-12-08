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

func TestChatClient_CompleteStructured_sendsTheSchemaAndReturnsTheRawContent(t *testing.T) {
	var request map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			writeJSON(t, w, map[string]any{"models": []any{}})
		case "/api/chat":
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode chat request: %v", err)
			}
			writeJSON(t, w, map[string]any{"message": map[string]any{"content": "```json\n{\"questions\":[]}\n```"}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	schema := map[string]any{"type": "object", "properties": map[string]any{"questions": map[string]any{"type": "array"}}}
	client := &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
	got, err := client.CompleteStructured(context.Background(), "gemma3:4b", "Write quiz questions.", "ATP facts", schema)
	if err != nil {
		t.Fatalf("CompleteStructured() error = %v", err)
	}
	if got != "```json\n{\"questions\":[]}\n```" {
		t.Fatalf("content = %q, want the raw reply for the caller to clean", got)
	}
	format, ok := request["format"].(map[string]any)
	if !ok || format["type"] != "object" || request["stream"] != false || request["tools"] != nil {
		t.Fatalf("request = %#v, want the schema as format without tools", request)
	}
	messages := request["messages"].([]any)
	user := messages[len(messages)-1].(map[string]any)["content"].(string)
	if !strings.Contains(user, "Write quiz questions.") || !strings.Contains(user, "ATP facts") {
		t.Fatalf("user message = %q, want instructions and the delimited note", user)
	}
}

func TestChatClient_CompleteStructured_rejectsBadInput(t *testing.T) {
	client := &ChatClient{Host: "127.0.0.1:1"}
	schema := map[string]any{"type": "object"}
	if _, err := client.CompleteStructured(context.Background(), "not a model!", "i", "d", schema); err == nil {
		t.Fatal("invalid model id accepted")
	}
	if _, err := client.CompleteStructured(context.Background(), "gemma3:4b", "i", "  ", schema); !errors.Is(err, ErrStructuredEmptyDocument) {
		t.Fatalf("empty document error = %v", err)
	}
	if _, err := client.CompleteStructured(context.Background(), "gemma3:4b", "i", "d", nil); err == nil {
		t.Fatal("missing schema accepted")
	}
}
