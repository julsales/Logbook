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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTagsServer(models []string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	srv := newTagsServer(nil)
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

	srv := newTagsServer([]string{"gemma3:4b"})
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

	srv := newTagsServer(nil)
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

	srv := newTagsServer(nil)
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

	srv := newTagsServer(nil)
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

func TestDefaultPullRejectsBinPathSymlink(t *testing.T) {
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	truePath, err := exec.LookPath("true")
	if err != nil {
		t.Fatalf("look path true: %v", err)
	}
	if err := os.Symlink(truePath, binPath); err != nil {
		t.Fatalf("symlink BinPath: %v", err)
	}

	p := &Puller{
		BinPath: binPath,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	err = p.defaultPull(context.Background(), "gemma3:4b", nil)
	if err == nil {
		t.Fatal("expected error for symlink BinPath")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
}

func TestDefaultPullRejectsBinPathOutsideAppData(t *testing.T) {
	setupIsolatedAppData(t)
	outside, err := exec.LookPath("true")
	if err != nil {
		t.Fatalf("look path true: %v", err)
	}

	p := &Puller{
		BinPath: outside,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	err = p.defaultPull(context.Background(), "gemma3:4b", nil)
	if err == nil {
		t.Fatal("expected error for BinPath outside app-data")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
}

func TestDefaultPullRejectsBinPathNotDesignatedOllama(t *testing.T) {
	appData := setupIsolatedAppData(t)
	ollamaDir := filepath.Dir(DefaultOllamaBinPath(appData))
	if err := os.MkdirAll(ollamaDir, 0o755); err != nil {
		t.Fatalf("mkdir ollama dir: %v", err)
	}
	imposter := filepath.Join(ollamaDir, "not-ollama")
	if err := os.WriteFile(imposter, []byte("#!/bin/sh\necho hijacked\n"), 0o755); err != nil {
		t.Fatalf("write imposter binary: %v", err)
	}

	p := &Puller{
		BinPath: imposter,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	err := p.defaultPull(context.Background(), "gemma3:4b", nil)
	if err == nil {
		t.Fatal("expected error for BinPath that is not the bundled ollama binary")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
}

func TestDefaultPullRejectsNonRegularBinPath(t *testing.T) {
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(binPath, 0o755); err != nil {
		t.Fatalf("mkdir BinPath as directory: %v", err)
	}

	p := &Puller{
		BinPath: binPath,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	err := p.defaultPull(context.Background(), "gemma3:4b", nil)
	if err == nil {
		t.Fatal("expected error for non-regular BinPath")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
}

func writePullStub(t *testing.T, script string) string {
	t.Helper()
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write pull stub: %v", err)
	}
	return binPath
}

func TestDefaultPullDrainsStdoutAndStderrConcurrently(t *testing.T) {
	chunk := strings.Repeat("x", 1024)
	script := "#!/bin/sh\n" +
		"i=0\n" +
		"while [ \"$i\" -lt 256 ]; do\n" +
		"printf '%s\\n' '" + chunk + "' >&2\n" +
		"i=$((i+1))\n" +
		"done\n" +
		"printf '%s\\n' '{\"status\":\"downloading\",\"completed\":1,\"total\":2}' >&2\n" +
		"printf '%s\\n' '{\"status\":\"success\",\"completed\":2,\"total\":2}'\n"
	binPath := writePullStub(t, script)

	var mu sync.Mutex
	var progress []PullProgress
	p := &Puller{
		BinPath: binPath,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	started := time.Now()
	if err := p.defaultPull(ctx, "gemma3:4b", func(pp PullProgress) {
		mu.Lock()
		progress = append(progress, pp)
		mu.Unlock()
	}); err != nil {
		t.Fatalf("defaultPull() error = %v", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("pull stalled for %s, want concurrent drain", elapsed)
	}
	if len(progress) == 0 {
		t.Fatal("expected progress from stderr before stdout closed")
	}
}
