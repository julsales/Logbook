package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"logbook/internal/testing/loopback"
)

func newTagsServer(t *testing.T, models []string) *httptest.Server {
	t.Helper()
	return loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		payload := map[string][]map[string]string{"models": make([]map[string]string, 0, len(models))}
		for _, name := range models {
			payload["models"] = append(payload["models"], map[string]string{"name": name})
		}
		_ = json.NewEncoder(w).Encode(payload)
	}))
}

func TestPullModels_unknownIDPullNotInvoked(t *testing.T) {
	t.Parallel()

	var pullCalls []string
	p := &Puller{
		Host: "127.0.0.1:11434",
		Pull: func(_ context.Context, modelID string, _ func(PullProgress)) error {
			pullCalls = append(pullCalls, modelID)
			return nil
		},
	}

	err := p.PullModels(context.Background(), "phi3:mini", nil)
	if !errors.Is(err, ErrUnknownModel) {
		t.Fatalf("PullModels() = %v, want ErrUnknownModel", err)
	}
	if len(pullCalls) != 0 {
		t.Fatalf("Pull invoked for %v, want no calls", pullCalls)
	}
}

func TestPullModels_rejectsGGUFAndURL(t *testing.T) {
	t.Parallel()

	srv := newTagsServer(t, nil)
	t.Cleanup(srv.Close)

	var pullCalls []string
	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
		Pull: func(_ context.Context, modelID string, _ func(PullProgress)) error {
			pullCalls = append(pullCalls, modelID)
			return nil
		},
	}

	for _, bad := range []string{
		"model.gguf",
		"http://evil.com/model",
		"https://evil.com/model",
	} {
		err := p.PullModels(context.Background(), bad, nil)
		if !errors.Is(err, ErrUnknownModel) {
			t.Fatalf("PullModels(%q) = %v, want ErrUnknownModel", bad, err)
		}
	}
	if len(pullCalls) != 0 {
		t.Fatalf("Pull invoked for rejected IDs: %v", pullCalls)
	}
}

func TestPullModels_rejectsWildcardHost(t *testing.T) {
	t.Parallel()

	p := &Puller{
		Host: "0.0.0.0:11434",
		Pull: func(_ context.Context, _ string, _ func(PullProgress)) error {
			t.Fatal("Pull should not be invoked for wildcard host")
			return nil
		},
	}

	err := p.PullModels(context.Background(), "gemma3:4b", nil)
	if !errors.Is(err, ErrWildcardBind) {
		t.Fatalf("PullModels() = %v, want ErrWildcardBind", err)
	}
}

func TestPullModels_skipsExistingModels(t *testing.T) {
	t.Parallel()

	srv := newTagsServer(t, []string{"gemma3:4b"})
	t.Cleanup(srv.Close)

	var pullCalls []string
	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
		Pull: func(_ context.Context, modelID string, _ func(PullProgress)) error {
			pullCalls = append(pullCalls, modelID)
			return nil
		},
	}

	if err := p.PullModels(context.Background(), "gemma3:4b", nil); err != nil {
		t.Fatalf("PullModels() error = %v", err)
	}
	if len(pullCalls) != 1 {
		t.Fatalf("Pull calls = %v, want only embed model", pullCalls)
	}
	if pullCalls[0] != EmbedModel {
		t.Fatalf("Pull calls[0] = %q, want %q", pullCalls[0], EmbedModel)
	}
}

func TestPullModels_progressCallbackFired(t *testing.T) {
	t.Parallel()

	srv := newTagsServer(t, nil)
	t.Cleanup(srv.Close)

	var progress []PullProgress
	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
		Pull: func(_ context.Context, modelID string, onProgress func(PullProgress)) error {
			if onProgress != nil {
				onProgress(PullProgress{
					Model:     modelID,
					Status:    "downloading",
					Completed: 42,
					Total:     100,
				})
			}
			return nil
		},
	}

	if err := p.PullModels(context.Background(), "gemma3:4b", func(pp PullProgress) {
		progress = append(progress, pp)
	}); err != nil {
		t.Fatalf("PullModels() error = %v", err)
	}
	if len(progress) == 0 {
		t.Fatal("progress callback was not invoked")
	}
}

func TestPullModels_chatThenEmbedRequested(t *testing.T) {
	t.Parallel()

	srv := newTagsServer(t, nil)
	t.Cleanup(srv.Close)

	var pullCalls []string
	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
		Pull: func(_ context.Context, modelID string, _ func(PullProgress)) error {
			pullCalls = append(pullCalls, modelID)
			return nil
		},
	}

	if err := p.PullModels(context.Background(), "llama3.2:3b", nil); err != nil {
		t.Fatalf("PullModels() error = %v", err)
	}
	want := []string{"llama3.2:3b", EmbedModel}
	if len(pullCalls) != len(want) {
		t.Fatalf("Pull calls = %v, want %v", pullCalls, want)
	}
	for i := range want {
		if pullCalls[i] != want[i] {
			t.Fatalf("Pull calls[%d] = %q, want %q", i, pullCalls[i], want[i])
		}
	}
}

func TestPullModels_logsOmitPlantedSecrets(t *testing.T) {
	t.Parallel()

	const plantedNote = "SECRET_NOTE_BODY_ATP_synthesis_xyz"
	const plantedPrompt = "SECRET_PROMPT_summarize_this_note"

	srv := newTagsServer(t, nil)
	t.Cleanup(srv.Close)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	var mu sync.Mutex
	var progressEvents []PullProgress
	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
		Logger:     logger,
		Pull: func(_ context.Context, modelID string, onProgress func(PullProgress)) error {
			_ = plantedNote
			_ = plantedPrompt
			if onProgress != nil {
				onProgress(PullProgress{
					Model:     modelID,
					Status:    plantedNote,
					Completed: 1,
					Total:     10,
				})
			}
			return nil
		},
	}

	if err := p.PullModels(context.Background(), "gemma3:4b", func(pp PullProgress) {
		mu.Lock()
		progressEvents = append(progressEvents, pp)
		mu.Unlock()
	}); err != nil {
		t.Fatalf("PullModels() error = %v", err)
	}

	out := buf.String()
	for _, banned := range []string{plantedNote, plantedPrompt} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if len(progressEvents) == 0 {
		t.Fatal("expected progress events for callback verification")
	}
}

func TestPullOne_skipsExistingAndDoesNotPullEmbed(t *testing.T) {
	t.Parallel()

	srv := newTagsServer(t, []string{"qwen3:4b"})
	t.Cleanup(srv.Close)

	var pullCalls []string
	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
		Pull: func(_ context.Context, modelID string, _ func(PullProgress)) error {
			pullCalls = append(pullCalls, modelID)
			return nil
		},
	}

	if err := p.PullOne(context.Background(), "qwen3:4b", nil); err != nil {
		t.Fatalf("PullOne() existing error = %v", err)
	}
	if len(pullCalls) != 0 {
		t.Fatalf("PullOne existing invoked %v, want skip", pullCalls)
	}

	if err := p.PullOne(context.Background(), "qwen3:8b", nil); err != nil {
		t.Fatalf("PullOne() missing error = %v", err)
	}
	if len(pullCalls) != 1 || pullCalls[0] != "qwen3:8b" {
		t.Fatalf("PullOne missing invoked %v, want [qwen3:8b]", pullCalls)
	}
}

func TestPullOne_rejectsUnofficialIDs(t *testing.T) {
	t.Parallel()

	var pullCalls []string
	p := &Puller{
		Host: "127.0.0.1:11434",
		Pull: func(_ context.Context, modelID string, _ func(PullProgress)) error {
			pullCalls = append(pullCalls, modelID)
			return nil
		},
	}
	for _, id := range []string{"model.gguf", "https://evil.example/qwen", "phi3:mini"} {
		if err := p.PullOne(context.Background(), id, nil); err == nil {
			t.Fatalf("PullOne(%q) error = nil, want rejection", id)
		}
	}
	if len(pullCalls) != 0 {
		t.Fatalf("Pull invoked for %v, want no calls", pullCalls)
	}
}

func TestListInstalled_returnsTagNames(t *testing.T) {
	t.Parallel()

	srv := newTagsServer(t, []string{"qwen3:8b", "nomic-embed-text:latest"})
	t.Cleanup(srv.Close)
	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
	}
	got, err := p.ListInstalled(context.Background())
	if err != nil {
		t.Fatalf("ListInstalled() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("ListInstalled() = %v, want 2 names", got)
	}
}

func TestDefaultPull_usesHTTPWhenServerPresent(t *testing.T) {
	t.Parallel()

	var pullBody string
	var progress []PullProgress
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
		case "/api/pull":
			if r.Method != http.MethodPost {
				http.Error(w, "method", http.StatusMethodNotAllowed)
				return
			}
			buf := new(bytes.Buffer)
			_, _ = buf.ReadFrom(r.Body)
			pullBody = buf.String()
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = w.Write([]byte("{\"status\":\"downloading\",\"completed\":1,\"total\":2}\n{\"status\":\"success\"}\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	if !strings.HasPrefix(srv.URL, "http://127.0.0.1:") {
		t.Fatalf("pull stub URL = %s, want http://127.0.0.1", srv.URL)
	}

	p := &Puller{
		Host:       "127.0.0.1:11434",
		TagsURL:    srv.URL + "/api/tags",
		HTTPClient: srv.Client(),
	}
	if err := p.PullOne(context.Background(), "qwen3:4b", func(pp PullProgress) {
		progress = append(progress, pp)
	}); err != nil {
		t.Fatalf("PullOne() error = %v", err)
	}
	if !strings.Contains(pullBody, "qwen3:4b") {
		t.Fatalf("pull body = %q, want model id", pullBody)
	}
	if len(progress) == 0 {
		t.Fatal("HTTP pull did not report progress")
	}
}

func TestCliPullRejectsBinPathOutsideAppData(t *testing.T) {
	setupIsolatedAppData(t)
	outside := filepath.Join(t.TempDir(), "ollama")
	if err := os.WriteFile(outside, []byte("#!/bin/sh\necho pwned\n"), 0o755); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	p := &Puller{BinPath: outside}
	err := p.cliPull(context.Background(), "qwen3:4b", nil)
	if err == nil {
		t.Fatal("cliPull() error = nil, want outside app-data rejection")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("cliPull() error = %v, want ErrBinaryRejected", err)
	}
}

func TestCliPullRejectsSymlinkBinPath(t *testing.T) {
	appData := setupIsolatedAppData(t)
	outside := filepath.Join(t.TempDir(), "ollama")
	if err := os.WriteFile(outside, []byte("#!/bin/sh\necho pwned\n"), 0o755); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	link := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	p := &Puller{BinPath: link}
	err := p.cliPull(context.Background(), "qwen3:4b", nil)
	if err == nil {
		t.Fatal("cliPull() error = nil, want symlink rejection")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("cliPull() error = %v, want ErrBinaryRejected", err)
	}
}
