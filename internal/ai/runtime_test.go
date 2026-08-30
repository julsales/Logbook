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
	"os/exec"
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

func TestSpawnFailureWrapsErrNotReady(t *testing.T) {
	r := NewRuntime(RuntimeConfig{
		BinPath: "/nonexistent/ollama-binary",
		Serve:   defaultServe,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if err == nil {
		t.Fatal("expected spawn error")
	}
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("expected ErrNotReady, got %v", err)
	}
}

func TestStartPollsThroughTransientNonOKHealth(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(srv.Close)

	r := NewRuntime(RuntimeConfig{
		HealthCheckURL:     srv.URL + "/api/tags",
		HealthPollInterval: 10 * time.Millisecond,
		HealthTimeout:      time.Second,
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := r.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if calls.Load() < 3 {
		t.Fatalf("health checks = %d, want polling through transient 503s", calls.Load())
	}
	if !r.Ready() {
		t.Fatal("Ready() = false after transient 503s recovered")
	}
	if err := r.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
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

func TestShutdownAbortsInFlightSpawn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(srv.Close)

	serveStarted := make(chan struct{})
	serveRelease := make(chan struct{})
	var shutdowns atomic.Int32

	r := NewRuntime(RuntimeConfig{
		HealthCheckURL: srv.URL + "/api/tags",
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			close(serveStarted)
			<-serveRelease
			return &countingProcessHandle{shutdowns: &shutdowns}, nil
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

	if err := r.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	close(serveRelease)

	select {
	case err := <-startDone:
		if err == nil {
			t.Fatal("Start() succeeded after Shutdown, want error")
		}
		if !errors.Is(err, ErrNotReady) {
			t.Fatalf("Start() error = %v, want ErrNotReady", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return after shutdown")
	}

	if r.Ready() {
		t.Fatal("Ready() = true after shutdown during spawn")
	}
	if shutdowns.Load() == 0 {
		t.Fatal("in-flight process was not shut down")
	}
}

type countingProcessHandle struct {
	shutdowns *atomic.Int32
}

func (p *countingProcessHandle) Shutdown(context.Context) error {
	p.shutdowns.Add(1)
	return nil
}

func TestStartRejectedWhileShutdownInProgress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
	}))
	t.Cleanup(srv.Close)

	shutdownStarted := make(chan struct{})
	shutdownRelease := make(chan struct{})
	var serveCalls atomic.Int32
	var shutdownOnce sync.Once

	r := NewRuntime(RuntimeConfig{
		HealthCheckURL: srv.URL + "/api/tags",
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			n := serveCalls.Add(1)
			if n == 1 {
				return &blockingShutdownHandle{
					started: shutdownStarted,
					release: shutdownRelease,
					once:    &shutdownOnce,
				}, nil
			}
			t.Error("serve should not spawn a replacement while Shutdown is in progress")
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := r.Start(context.Background()); err != nil {
		t.Fatalf("initial Start() error = %v", err)
	}
	if !r.Ready() {
		t.Fatal("runtime should be ready before shutdown")
	}

	shutdownDone := make(chan error, 1)
	go func() {
		shutdownDone <- r.Shutdown(context.Background())
	}()

	select {
	case <-shutdownStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("process shutdown did not start")
	}

	restartDone := make(chan error, 1)
	go func() {
		restartDone <- r.Start(context.Background())
	}()

	select {
	case err := <-restartDone:
		if err == nil {
			t.Fatal("Start() succeeded while Shutdown was still waiting for the child")
		}
		if !errors.Is(err, ErrNotReady) {
			t.Fatalf("Start() during shutdown error = %v, want ErrNotReady", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start() blocked while Shutdown was in progress")
	}

	if r.Ready() {
		t.Fatal("Ready() = true before Shutdown returned")
	}
	if serveCalls.Load() != 1 {
		t.Fatalf("serve calls = %d, want 1", serveCalls.Load())
	}

	close(shutdownRelease)

	select {
	case err := <-shutdownDone:
		if err != nil {
			t.Fatalf("Shutdown() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Shutdown did not return after process exit")
	}

	if r.Ready() {
		t.Fatal("Ready() = true after Shutdown returned")
	}
}

type blockingShutdownHandle struct {
	started chan struct{}
	release chan struct{}
	once    *sync.Once
}

func (p *blockingShutdownHandle) Shutdown(context.Context) error {
	if p.once != nil {
		p.once.Do(func() { close(p.started) })
	}
	<-p.release
	return nil
}

func TestValidateHostRequiresFixedPort(t *testing.T) {
	if err := validateHost("127.0.0.1:11434"); err != nil {
		t.Fatalf("127.0.0.1:11434 error = %v", err)
	}
	if err := validateHost("localhost:11434"); err != nil {
		t.Fatalf("localhost:11434 error = %v", err)
	}

	err := validateHost("127.0.0.1:11435")
	if err == nil {
		t.Fatal("expected error for non-11434 port")
	}
	if errors.Is(err, ErrWildcardBind) {
		t.Fatalf("got ErrWildcardBind for loopback non-default port: %v", err)
	}
	if !strings.Contains(err.Error(), "11434") {
		t.Fatalf("error = %v, want mention of required port 11434", err)
	}

	if err := NewRuntime(RuntimeConfig{
		Host: "127.0.0.1:9999",
		Serve: func(ctx context.Context, rt *Runtime) (ProcessHandle, error) {
			t.Fatal("serve should not run for rejected host")
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil))).Start(context.Background()); err == nil {
		t.Fatal("Start() succeeded for host on port 9999")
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
