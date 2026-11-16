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
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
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
	payload, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": delta}}}})
	_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
}
