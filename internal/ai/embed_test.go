package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatClient_Embed_returnsVectorsWithoutLoggingText(t *testing.T) {
	t.Parallel()

	const planted = "SECRET_CHUNK_TEXT_xyz"
	var captured embedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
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
		_ = json.NewEncoder(w).Encode(embedResponse{
			Embeddings: [][]float32{{0.1, 0.2, 0.3, 0.4}},
		})
	}))
	t.Cleanup(srv.Close)

	var buf bytes.Buffer
	client := &ChatClient{
		Host:       "127.0.0.1:11434",
		EmbedURL:   srv.URL + "/api/embed",
		HTTPClient: srv.Client(),
		Logger:     slog.New(slog.NewJSONHandler(&buf, nil)),
	}

	got, err := client.Embed(context.Background(), EmbedModel, []string{planted})
	if err != nil {
		t.Fatalf("Embed() error = %v", err)
	}
	if len(got) != 1 || len(got[0]) != 4 {
		t.Fatalf("Embed() = %v, want one 4-dim vector", got)
	}
	if captured.Model != EmbedModel {
		t.Fatalf("request model = %q, want %q", captured.Model, EmbedModel)
	}
	if len(captured.Input) != 1 || captured.Input[0] != planted {
		t.Fatalf("request input = %#v, want planted text", captured.Input)
	}
	if strings.Contains(buf.String(), planted) {
		t.Fatalf("log leaked chunk text: %s", buf.String())
	}
}

func TestChatClient_Embed_emptyInputSkipsHTTP(t *testing.T) {
	t.Parallel()

	client := &ChatClient{
		Host: "127.0.0.1:11434",
		HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("unexpected HTTP call")
			return nil, nil
		})},
	}

	got, err := client.Embed(context.Background(), EmbedModel, nil)
	if err != nil {
		t.Fatalf("Embed() error = %v", err)
	}
	if got != nil {
		t.Fatalf("Embed() = %v, want nil", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
