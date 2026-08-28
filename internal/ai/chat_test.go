package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestChatClient_Complete_requestSeparatesSystemAndDocument(t *testing.T) {
	t.Parallel()

	const document = "Mitochondria are the powerhouse of the cell."
	var captured chatCompletionRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &captured); err != nil {
			t.Fatalf("unmarshal request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{{Message: struct {
				Content string `json:"content"`
			}{Content: "ok"}}},
		})
	}))
	t.Cleanup(srv.Close)

	client := &ChatClient{
		Host:           "127.0.0.1:11434",
		CompletionsURL: srv.URL + "/v1/chat/completions",
		HTTPClient:     srv.Client(),
	}

	if _, err := client.Complete(context.Background(), "gemma3:4b", document); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if len(captured.Messages) != 2 {
		t.Fatalf("messages len = %d, want 2", len(captured.Messages))
	}
	if captured.Messages[0].Role != "system" {
		t.Fatalf("messages[0].role = %q, want system", captured.Messages[0].Role)
	}
	if captured.Messages[1].Role != "user" {
		t.Fatalf("messages[1].role = %q, want user", captured.Messages[1].Role)
	}
	if strings.Contains(captured.Messages[0].Content, document) {
		t.Fatalf("system message must not contain document text")
	}
	if captured.Messages[0].Content != systemPrompt {
		t.Fatalf("system message = %q, want fixed system prompt", captured.Messages[0].Content)
	}
	userContent := captured.Messages[1].Content
	if !strings.Contains(userContent, UntrustedBegin) || !strings.Contains(userContent, UntrustedEnd) {
		t.Fatalf("user message missing delimiters: %q", userContent)
	}
	if !strings.Contains(userContent, document) {
		t.Fatalf("user message must contain document between delimiters: %q", userContent)
	}
	if captured.Model != "gemma3:4b" {
		t.Fatalf("model = %q, want gemma3:4b", captured.Model)
	}
}

func TestChatClient_Complete_rejectsUnknownModelAndGGUF(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("HTTP must not be called for rejected model IDs")
	}))
	t.Cleanup(srv.Close)

	client := &ChatClient{
		Host:           "127.0.0.1:11434",
		CompletionsURL: srv.URL + "/v1/chat/completions",
		HTTPClient:     srv.Client(),
	}

	for _, bad := range []string{
		"phi3:mini",
		"model.gguf",
		"http://evil.com/model",
	} {
		_, err := client.Complete(context.Background(), bad, "note body")
		if !errors.Is(err, ErrUnknownModel) {
			t.Fatalf("Complete(%q) = %v, want ErrUnknownModel", bad, err)
		}
	}
}

func TestChatClient_Complete_rejectsWildcardHost(t *testing.T) {
	t.Parallel()

	client := &ChatClient{
		Host: "0.0.0.0:11434",
	}

	_, err := client.Complete(context.Background(), "gemma3:4b", "note body")
	if !errors.Is(err, ErrWildcardBind) {
		t.Fatalf("Complete() = %v, want ErrWildcardBind", err)
	}
}

func TestChatClient_Complete_logsOmitDocumentAndResponse(t *testing.T) {
	t.Parallel()

	const plantedDocument = "SECRET_NOTE_BODY_ATP_synthesis_xyz"
	const plantedResponse = "SECRET_ASSISTANT_reply_summarize_this"

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{{Message: struct {
				Content string `json:"content"`
			}{Content: plantedResponse}}},
		})
	}))
	t.Cleanup(srv.Close)

	var mu sync.Mutex
	client := &ChatClient{
		Host:           "127.0.0.1:11434",
		CompletionsURL: srv.URL + "/v1/chat/completions",
		HTTPClient:     srv.Client(),
		Logger:         logger,
	}

	got, err := client.Complete(context.Background(), "gemma3:4b", plantedDocument)
	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if got != plantedResponse {
		t.Fatalf("Complete() = %q, want planted response for callback check", got)
	}

	out := buf.String()
	for _, banned := range []string{plantedDocument, plantedResponse} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if !strings.Contains(out, "gemma3:4b") {
		t.Fatalf("log should include model id for observability: %s", out)
	}
}

func TestChatClient_Complete_returnsAssistantContent(t *testing.T) {
	t.Parallel()

	const want = "This note explains cellular respiration."

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(chatCompletionResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{{Message: struct {
				Content string `json:"content"`
			}{Content: want}}},
		})
	}))
	t.Cleanup(srv.Close)

	client := &ChatClient{
		Host:           "127.0.0.1:11434",
		CompletionsURL: srv.URL + "/v1/chat/completions",
		HTTPClient:     srv.Client(),
	}

	got, err := client.Complete(context.Background(), "llama3.2:3b", "note about respiration")
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if got != want {
		t.Fatalf("Complete() = %q, want %q", got, want)
	}
}
