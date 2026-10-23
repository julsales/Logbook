package ai

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStartPull_installsEngineThenPulls(t *testing.T) {
	var ready atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/tags":
			if !ready.Load() {
				http.Error(w, "starting", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/pull":
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = w.Write([]byte("{\"status\":\"success\"}\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	var mu sync.Mutex
	var events []map[string]any
	mgr := NewModelManager(slog.New(slog.NewTextHandler(io.Discard, nil)), func(event string, payload map[string]any) {
		if event != "model:pull" {
			return
		}
		mu.Lock()
		events = append(events, payload)
		mu.Unlock()
	})

	var ensured atomic.Bool
	rt := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		AppDataRoot:    t.TempDir(),
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		EnsureBinary: func(ctx context.Context, appData string, onProgress func(InstallProgress)) (string, error) {
			ensured.Store(true)
			if onProgress != nil {
				onProgress(InstallProgress{Status: installStatusDownload, Completed: 50, Total: 100})
			}
			return "/tmp/ollama-stub", nil
		},
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			ready.Store(true)
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	job, err := mgr.StartPull(rt, "qwen3:4b")
	if err != nil {
		t.Fatalf("StartPull() error = %v", err)
	}
	if job == "" {
		t.Fatal("StartPull() job id is empty")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		for _, payload := range events {
			if payload["status"] == "done" {
				mu.Unlock()
				if !ensured.Load() {
					t.Fatal("StartPull() finished without installing the engine")
				}
				return
			}
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("StartPull() never emitted done")
}

func TestStartPull_waitsForSlowGPUDiscovery(t *testing.T) {
	readyAt := time.Now().Add(6 * time.Second)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/tags":
			timer := time.NewTimer(time.Until(readyAt))
			defer timer.Stop()
			select {
			case <-r.Context().Done():
				return
			case <-timer.C:
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/pull":
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = w.Write([]byte("{\"status\":\"success\"}\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	terminal := make(chan string, 1)
	mgr := NewModelManager(slog.New(slog.NewTextHandler(io.Discard, nil)), func(event string, payload map[string]any) {
		if event != "model:pull" {
			return
		}
		status := payload["status"]
		if status == "done" || status == "error" {
			terminal <- status.(string)
		}
	})
	rt := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := mgr.StartPull(rt, "qwen3:4b"); err != nil {
		t.Fatalf("StartPull() error = %v", err)
	}
	select {
	case status := <-terminal:
		if status != "done" {
			t.Fatalf("terminal status = %q, want done", status)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("StartPull() did not finish after slow GPU discovery")
	}
}

func TestStartPull_reportsEngineInstallFailure(t *testing.T) {
	var mu sync.Mutex
	var events []map[string]any
	mgr := NewModelManager(slog.New(slog.NewTextHandler(io.Discard, nil)), func(event string, payload map[string]any) {
		mu.Lock()
		events = append(events, payload)
		mu.Unlock()
	})

	rt := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: "http://127.0.0.1:1/api/tags",
		HTTPClient:     &http.Client{Timeout: 50 * time.Millisecond},
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			return nil, io.ErrUnexpectedEOF
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := mgr.StartPull(rt, "qwen3:4b"); err != nil {
		t.Fatalf("StartPull() error = %v, want job id with async failure", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		for _, payload := range events {
			if payload["status"] == "error" {
				mu.Unlock()
				return
			}
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("StartPull() never emitted error after serve failure")
}
