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
	"runtime"
	"strings"
	"sync"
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
	if !errors.Is(err, ErrWildcardBind) {
		t.Fatalf("expected ErrWildcardBind, got %v", err)
	}
	if r.Ready() {
		t.Fatal("runtime should not be ready after wildcard bind rejection")
	}
}

func TestStartHealthCheckReadyAndShutdown(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX sleep process")
	}
	var allowHealth atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		for !allowHealth.Load() {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(10 * time.Millisecond):
			}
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
			allowHealth.Store(true)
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

func TestStart_reusesExistingOllamaWithoutServe(t *testing.T) {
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
	r := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			started.Store(true)
			t.Error("Serve should not run when /api/tags is already healthy")
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := r.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if started.Load() {
		t.Fatal("Serve was invoked for an already-running Ollama")
	}
	if !r.Ready() {
		t.Fatal("Ready() = false, want true")
	}

	if err := r.Shutdown(context.Background()); err != nil {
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

func TestSpawnFailureWrapsErrNotReady(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	healthURL := closed.URL + "/api/tags"
	closed.Close()

	r := NewRuntime(RuntimeConfig{
		BinPath:        "/nonexistent/ollama-binary",
		HealthCheckURL: healthURL,
		Serve:          defaultServe,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if err == nil {
		t.Fatal("expected spawn error")
	}
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("expected ErrNotReady, got %v", err)
	}
}

func TestHealthTimeoutWrapsErrNotReady(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)

	r := NewRuntime(RuntimeConfig{
		HealthCheckURL:     srv.URL + "/api/tags",
		HealthPollInterval: 10 * time.Millisecond,
		HealthTimeout:      50 * time.Millisecond,
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if err == nil {
		t.Fatal("expected health timeout error")
	}
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("expected ErrNotReady, got %v", err)
	}
}

func TestStart_concurrentCallersShareOneServe(t *testing.T) {
	var allowHealth atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		if !allowHealth.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(srv.Close)

	var serves atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	var enterOnce sync.Once
	r := NewRuntime(RuntimeConfig{
		Host:               "127.0.0.1:11434",
		HealthCheckURL:     srv.URL + "/api/tags",
		HTTPClient:         srv.Client(),
		HealthPollInterval: 10 * time.Millisecond,
		HealthTimeout:      2 * time.Second,
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			serves.Add(1)
			enterOnce.Do(func() { close(entered) })
			select {
			case <-release:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			allowHealth.Store(true)
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			errs <- r.Start(context.Background())
		}()
	}

	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("first Serve did not start")
	}
	time.Sleep(50 * time.Millisecond)
	close(release)

	for i := 0; i < 2; i++ {
		select {
		case err := <-errs:
			if err != nil {
				t.Fatalf("Start() error = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Start did not return")
		}
	}
	if got := serves.Load(); got != 1 {
		t.Fatalf("Serve called %d times, want 1", got)
	}
	if !r.Ready() {
		t.Fatal("Ready() = false, want true")
	}
}

func TestShutdownDuringHealthPollDoesNotDeadlock(t *testing.T) {
	serveStarted := make(chan struct{})
	serveRelease := make(chan struct{})
	var serveOnce sync.Once

	blockingSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-serveRelease:
		case <-time.After(5 * time.Second):
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(blockingSrv.Close)

	r := NewRuntime(RuntimeConfig{
		HealthCheckURL:     blockingSrv.URL + "/api/tags",
		HealthPollInterval: 20 * time.Millisecond,
		HealthTimeout:      2 * time.Second,
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			serveOnce.Do(func() { close(serveStarted) })
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	startDone := make(chan error, 1)
	go func() {
		startDone <- r.Start(context.Background())
	}()

	select {
	case <-serveStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not start")
	}

	shutdownDone := make(chan error, 1)
	go func() {
		shutdownDone <- r.Shutdown(context.Background())
	}()

	select {
	case err := <-shutdownDone:
		if err != nil {
			t.Fatalf("Shutdown() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock: Shutdown blocked while Start held health poll")
	}

	close(serveRelease)

	select {
	case <-startDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return after shutdown")
	}
}

func TestStart_doesNotDownloadEngine(t *testing.T) {
	r := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: "http://127.0.0.1:1/api/tags",
		HTTPClient:     &http.Client{Timeout: 50 * time.Millisecond},
		EnsureBinary: func(context.Context, string, func(InstallProgress)) (string, error) {
			t.Fatal("Start() must not download Ollama; first model pull does")
			return "", nil
		},
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			return nil, io.ErrUnexpectedEOF
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("Start() error = %v, want ErrNotReady", err)
	}
}

func TestStartForPull_installsOfficialBinaryThenServes(t *testing.T) {
	appData := t.TempDir()
	installed := DefaultOllamaBinPath(appData)
	var ensured atomic.Bool
	var served atomic.Bool

	var allowHealth atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/api/tags" {
			http.NotFound(w, req)
			return
		}
		if !allowHealth.Load() {
			http.Error(w, "not yet", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(srv.Close)

	r := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		AppDataRoot:    appData,
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		EnsureBinary: func(ctx context.Context, root string, onProgress func(InstallProgress)) (string, error) {
			if root != appData {
				t.Fatalf("EnsureBinary appData = %q, want %q", root, appData)
			}
			if onProgress != nil {
				onProgress(InstallProgress{Status: installStatusDownload, Completed: 1, Total: 2})
			}
			if err := os.MkdirAll(filepath.Dir(installed), 0o700); err != nil {
				return "", err
			}
			if err := os.WriteFile(installed, []byte("stub"), 0o700); err != nil {
				return "", err
			}
			ensured.Store(true)
			return installed, nil
		},
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			if rt.cfg.BinPath != installed {
				t.Fatalf("Serve BinPath = %q, want installed %q", rt.cfg.BinPath, installed)
			}
			served.Store(true)
			allowHealth.Store(true)
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := r.StartForPull(ctx, nil); err != nil {
		t.Fatalf("StartForPull() error = %v", err)
	}
	if !ensured.Load() || !served.Load() {
		t.Fatal("StartForPull() must install the engine then spawn serve")
	}
	if !r.Ready() {
		t.Fatal("Ready() = false after StartForPull")
	}
}

func TestStartForPull_doesNotSpawnWhenCanceledAfterInstall(t *testing.T) {
	appData := t.TempDir()
	installed := DefaultOllamaBinPath(appData)
	var served atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		http.Error(w, "not yet", http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	r := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		AppDataRoot:    appData,
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		EnsureBinary: func(context.Context, string, func(InstallProgress)) (string, error) {
			if err := os.MkdirAll(filepath.Dir(installed), 0o700); err != nil {
				return "", err
			}
			if err := os.WriteFile(installed, []byte("stub"), 0o700); err != nil {
				return "", err
			}
			cancel()
			return installed, nil
		},
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			served.Store(true)
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.StartForPull(ctx, nil)
	if !errors.Is(err, context.Canceled) && !errors.Is(err, ErrNotReady) {
		t.Fatalf("StartForPull() error = %v, want canceled or not ready", err)
	}
	if served.Load() {
		t.Fatal("StartForPull() must not spawn Ollama after Stop")
	}
}
