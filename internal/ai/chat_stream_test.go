package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatClient_CompleteStream_emitsDeltasAndReturnsReply(t *testing.T) {
	t.Parallel()

	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			writeTestOllamaTags(w)
			return
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		w.Header().Set("Content-Type", "text/event-stream")
		for _, delta := range []string{"Cells ", "make ", "ATP."} {
			writeTestStreamDelta(w, delta)
		}
		_, _ = fmt.Fprint(w, `{"message":{"role":"assistant","content":""},"done":true}`+"\n")
	}))
	t.Cleanup(srv.Close)

	var deltas []string
	got, err := testStreamClient(srv).CompleteStream(context.Background(), "gemma3:4b", "Summarize.", "note", func(delta string) {
		deltas = append(deltas, delta)
	})
	if err != nil {
		t.Fatalf("CompleteStream() error = %v", err)
	}
	if got != "Cells make ATP." {
		t.Fatalf("CompleteStream() = %q", got)
	}
	if strings.Join(deltas, "|") != "Cells |make |ATP." {
		t.Fatalf("deltas = %q", deltas)
	}
	if captured["stream"] != true {
		t.Fatalf("request stream = %v, want true", captured["stream"])
	}
}

func TestChatClient_CompleteStream_returnsPartialOnCancel(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			writeTestOllamaTags(w)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		writeTestStreamDelta(w, "Partial ")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	got, err := testStreamClient(srv).CompleteStream(ctx, "gemma3:4b", "", "note", func(string) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CompleteStream() error = %v, want context.Canceled", err)
	}
	if got != "Partial " {
		t.Fatalf("CompleteStream() partial = %q, want %q", got, "Partial ")
	}
}

func TestChatClient_CompleteStream_rejectsOversizedStream(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			writeTestOllamaTags(w)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk := strings.Repeat("x", 64<<10)
		for i := 0; i < 20; i++ {
			writeTestStreamDelta(w, chunk)
		}
	}))
	t.Cleanup(srv.Close)

	if _, err := testStreamClient(srv).CompleteStream(context.Background(), "gemma3:4b", "", "note", func(string) {}); err == nil {
		t.Fatal("CompleteStream() error = nil, want oversized stream rejection")
	}
}

func testStreamClient(srv *httptest.Server) *ChatClient {
	return &ChatClient{
		Host:           "127.0.0.1:11434",
		CompletionsURL: srv.URL + "/v1/chat/completions",
		HTTPClient:     srv.Client(),
	}
}

func writeTestStreamDelta(w io.Writer, delta string) {
	payload, _ := json.Marshal(map[string]any{"message": map[string]any{"role": "assistant", "content": delta}, "done": false})
	_, _ = fmt.Fprintf(w, "%s\n", payload)
}

// testOllamaReply is a non-streamed /api/chat response body.
func testOllamaReply(content string) string {
	payload, _ := json.Marshal(map[string]any{"message": map[string]any{"role": "assistant", "content": content}, "done": true})
	return string(payload) + "\n"
}

func TestChatClient_Complete_usesNativeChatWithContextWindowAndKeepAlive(t *testing.T) {
	t.Parallel()

	var captured map[string]any
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			writeTestOllamaTags(w)
			return
		}
		path = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		_, _ = io.WriteString(w, testOllamaReply("ok"))
	}))
	t.Cleanup(srv.Close)

	if _, err := testStreamClient(srv).Complete(context.Background(), "llama3.2:3b", "note"); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if path != "/api/chat" {
		t.Fatalf("path = %q, want /api/chat: only the native API accepts num_ctx", path)
	}
	// Ollama streams /api/chat by default, so a non-streamed call must say so.
	if stream, ok := captured["stream"]; !ok || stream != false {
		t.Fatalf("stream = %v (present %v), want explicit false", stream, ok)
	}
	options, _ := captured["options"].(map[string]any)
	if options["num_ctx"] != float64(ChatContextTokens) {
		t.Fatalf("options.num_ctx = %v, want %d", options["num_ctx"], ChatContextTokens)
	}
	if captured["keep_alive"] != ChatKeepAlive {
		t.Fatalf("keep_alive = %v, want %q", captured["keep_alive"], ChatKeepAlive)
	}
}

func TestChatClient_Complete_reportsOllamaErrorLine(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			writeTestOllamaTags(w)
			return
		}
		_, _ = io.WriteString(w, `{"error":"model requires more system memory"}`+"\n")
	}))
	t.Cleanup(srv.Close)

	if _, err := testStreamClient(srv).Complete(context.Background(), "llama3.2:3b", "note"); err == nil {
		t.Fatal("Complete() error = nil, want the Ollama error")
	}
}
