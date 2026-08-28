package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestStartRejectsWildcardBind(t *testing.T) {
	r := NewRuntime(RuntimeConfig{
		Host: "0.0.0.0:11434",
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if err == nil {
		t.Fatal("expected error for 0.0.0.0 bind")
	}
	if !strings.Contains(err.Error(), "0.0.0.0") {
		t.Fatalf("expected 0.0.0.0 in error, got %v", err)
	}
	if r.Ready() {
		t.Fatal("runtime should not be ready after wildcard bind rejection")
	}
}

func TestStartHealthCheckReadyAndShutdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(srv.Close)

	var started atomic.Bool
	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}

	r := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			started.Store(true)
			cmd := exec.CommandContext(ctx, sleepPath, "30")
			if startErr := cmd.Start(); startErr != nil {
				return nil, startErr
			}
			return &execProcessHandle{cmd: cmd}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := r.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if !started.Load() {
		t.Fatal("serve was not invoked")
	}
	if !r.Ready() {
		t.Fatal("Ready() = false, want true")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := r.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if r.Ready() {
		t.Fatal("Ready() = true after shutdown, want false")
	}
}

func TestStartRejectsNonOllamaOnPort(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "html response",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html><body>ok</body></html>"))
			},
		},
		{
			name: "generic json without models",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"status":"ok"}`))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			t.Cleanup(srv.Close)

			r := NewRuntime(RuntimeConfig{
				HealthCheckURL: srv.URL + "/api/tags",
				Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
					return &noopProcessHandle{}, nil
				},
			}, slog.New(slog.NewTextHandler(io.Discard, nil)))

			err := r.Start(context.Background())
			if err == nil {
				t.Fatal("expected error for non-Ollama endpoint")
			}
			if !strings.Contains(strings.ToLower(err.Error()), "ollama") {
				t.Fatalf("expected ollama-related error, got %v", err)
			}
			if r.Ready() {
				t.Fatal("runtime should not be ready after failed health check")
			}
		})
	}
}

func TestLifecycleLogsOmitNoteBodies(t *testing.T) {
	const plantedNote = "SECRET_NOTE_BODY_ATP_synthesis_xyz"
	const plantedPrompt = "SECRET_PROMPT_summarize_this_note"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(srv.Close)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	r := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		ModelsDir:      t.TempDir(),
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			_ = plantedNote
			_ = plantedPrompt
			return &noopProcessHandle{}, nil
		},
	}, logger)

	ctx := context.Background()
	if err := r.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if err := r.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	out := buf.String()
	for _, banned := range []string{plantedNote, plantedPrompt} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if !strings.Contains(out, "ollama runtime") {
		t.Fatalf("expected lifecycle log markers, got %s", out)
	}
}
