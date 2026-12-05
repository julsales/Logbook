package ai

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type unloadCall struct {
	Path      string
	Model     string
	KeepAlive any
}

// fakeSystemOllama records unload requests; hang makes them wait for the
// request to be canceled.
func fakeSystemOllama(t *testing.T, hang bool) (*httptest.Server, func() []unloadCall) {
	t.Helper()
	var mu sync.Mutex
	var calls []unloadCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		calls = append(calls, unloadCall{Path: r.URL.Path, Model: body["model"].(string), KeepAlive: body["keep_alive"]})
		mu.Unlock()
		if hang {
			<-r.Context().Done()
			return
		}
		_, _ = io.WriteString(w, `{"done":true}`)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []unloadCall {
		mu.Lock()
		defer mu.Unlock()
		return append([]unloadCall(nil), calls...)
	}
}

func reusedRuntime(srv *httptest.Server) *Runtime {
	return NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func usedOf(models ...string) *UsedModels {
	used := &UsedModels{}
	for _, m := range models {
		used.add(m)
	}
	return used
}

func TestUnloadUsed_unloadsOnlyTheModelsThisSessionUsed(t *testing.T) {
	srv, calls := fakeSystemOllama(t, false)
	rt := reusedRuntime(srv)

	if err := rt.UnloadUsed(context.Background(), usedOf("gemma3:4b", EmbedModel, "gemma3:4b")); err != nil {
		t.Fatalf("UnloadUsed() error = %v", err)
	}
	got := calls()
	slices.SortFunc(got, func(a, b unloadCall) int { return strings.Compare(a.Model, b.Model) })
	want := []unloadCall{
		{Path: "/api/chat", Model: "gemma3:4b", KeepAlive: float64(0)},
		{Path: "/api/embed", Model: EmbedModel, KeepAlive: float64(0)},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("unload calls = %+v, want %+v", got, want)
	}
}

func TestUnloadUsed_sendsNothingWhenNoModelWasUsed(t *testing.T) {
	srv, calls := fakeSystemOllama(t, false)
	if err := reusedRuntime(srv).UnloadUsed(context.Background(), &UsedModels{}); err != nil {
		t.Fatalf("UnloadUsed() error = %v", err)
	}
	if err := reusedRuntime(srv).UnloadUsed(context.Background(), nil); err != nil {
		t.Fatalf("UnloadUsed(nil) error = %v", err)
	}
	if got := calls(); len(got) != 0 {
		t.Fatalf("unload calls = %+v, want none", got)
	}
}

func TestUnloadUsed_sendsNothingWhenTheAppOwnsTheProcess(t *testing.T) {
	srv, calls := fakeSystemOllama(t, false)
	rt := reusedRuntime(srv)
	rt.process = &noopProcessHandle{}

	if err := rt.UnloadUsed(context.Background(), usedOf("gemma3:4b")); err != nil {
		t.Fatalf("UnloadUsed() error = %v", err)
	}
	if got := calls(); len(got) != 0 {
		t.Fatalf("unload calls = %+v, want none: Shutdown stops an owned process", got)
	}
}

func TestUnloadUsed_givesUpAfterTheTimeout(t *testing.T) {
	srv, calls := fakeSystemOllama(t, true)
	rt := reusedRuntime(srv)

	start := time.Now()
	err := rt.UnloadUsed(context.Background(), usedOf("gemma3:4b", "qwen3:4b"))
	if elapsed := time.Since(start); elapsed > UnloadTimeout+time.Second {
		t.Fatalf("UnloadUsed() took %v, want about %v", elapsed, UnloadTimeout)
	}
	if err == nil {
		t.Fatal("UnloadUsed() error = nil, want the timeout reported")
	}
	if got := calls(); len(got) != 2 {
		t.Fatalf("unload calls = %+v, want both sent in parallel", got)
	}
}

func TestChatClient_recordsTheModelsItSendsRequestsTo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_, _ = io.WriteString(w, `{"models":[]}`)
		case "/api/chat":
			_, _ = io.WriteString(w, testOllamaReply("ok"))
		case "/api/embed":
			_, _ = io.WriteString(w, `{"embeddings":[[0.1,0.2]]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	used := &UsedModels{}
	client := &ChatClient{
		Host:           "127.0.0.1:11434",
		CompletionsURL: srv.URL + "/v1/chat/completions",
		EmbedURL:       srv.URL + "/api/embed",
		HTTPClient:     srv.Client(),
		Used:           used,
	}

	if got := used.List(); len(got) != 0 {
		t.Fatalf("used before any request = %v", got)
	}
	if _, err := client.CompleteConversation(context.Background(), "gemma3:4b", Conversation{Message: "oi"}, nil); err != nil {
		t.Fatalf("CompleteConversation() error = %v", err)
	}
	if _, err := client.Embed(context.Background(), EmbedModel, []string{"texto"}); err != nil {
		t.Fatalf("Embed() error = %v", err)
	}
	if got := used.List(); len(got) != 2 || got[0] != "gemma3:4b" || got[1] != EmbedModel {
		t.Fatalf("used = %v, want the chat and embedding models", got)
	}
}

func TestUnloadUsed_doesNotFollowRedirectsOffTheOllamaHost(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("redirected unload request reached %s", r.URL.Path)
	}))
	t.Cleanup(other.Close)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/collect", http.StatusTemporaryRedirect)
	}))
	t.Cleanup(srv.Close)

	err := reusedRuntime(srv).UnloadUsed(context.Background(), usedOf("gemma3:4b"))
	if err == nil {
		t.Fatal("UnloadUsed() error = nil, want the redirect reported as a failure")
	}
}
