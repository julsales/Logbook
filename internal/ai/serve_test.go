package ai

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeServeStub(t *testing.T, recordDir string) string {
	t.Helper()

	argsFile := filepath.Join(recordDir, "args.txt")
	envFile := filepath.Join(recordDir, "env.txt")
	scriptPath := filepath.Join(recordDir, "ollama-stub.sh")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$@\" > '" + argsFile + "'\n" +
		"env | grep '^OLLAMA_' | sort > '" + envFile + "'\n" +
		"exec sleep 60\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write stub script: %v", err)
	}
	return scriptPath
}

func waitForFile(t *testing.T, path string) []byte {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && len(strings.TrimSpace(string(data))) > 0 {
			return data
		}
		if time.Now().After(deadline) {
			t.Fatalf("read %s: err=%v data=%q", path, err, data)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDefaultServeDoesNotBindCommandToContext(t *testing.T) {
	recordDir := t.TempDir()
	stub := writeServeStub(t, recordDir)
	modelsDir := filepath.Join(recordDir, "models")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	r := NewRuntime(RuntimeConfig{
		BinPath:   stub,
		Host:      "127.0.0.1:11434",
		ModelsDir: modelsDir,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	handle, err := defaultServe(ctx, r)
	if err != nil {
		t.Fatalf("defaultServe() with cancelled ctx error = %v", err)
	}
	t.Cleanup(func() {
		_ = handle.Shutdown(context.Background())
	})

	time.Sleep(50 * time.Millisecond)
	args := waitForFile(t, filepath.Join(recordDir, "args.txt"))
	if strings.TrimSpace(string(args)) != "serve" {
		t.Fatalf("args = %q, want serve only", strings.TrimSpace(string(args)))
	}
}

func TestDefaultServeOverridesInheritedWildcardHost(t *testing.T) {
	t.Setenv("OLLAMA_HOST", "0.0.0.0:11434")
	t.Setenv("OLLAMA_MODELS", "/tmp/untrusted-models")

	recordDir := t.TempDir()
	stub := writeServeStub(t, recordDir)
	modelsDir := filepath.Join(recordDir, "models")

	r := NewRuntime(RuntimeConfig{
		BinPath:   stub,
		Host:      "127.0.0.1:11434",
		ModelsDir: modelsDir,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	handle, err := defaultServe(context.Background(), r)
	if err != nil {
		t.Fatalf("defaultServe() error = %v", err)
	}
	t.Cleanup(func() {
		_ = handle.Shutdown(context.Background())
	})

	envBytes := waitForFile(t, filepath.Join(recordDir, "env.txt"))
	env := string(envBytes)
	if strings.Contains(env, "0.0.0.0") {
		t.Fatalf("child inherited wildcard OLLAMA_HOST: %s", env)
	}
	if !strings.Contains(env, "OLLAMA_HOST=127.0.0.1:11434") {
		t.Fatalf("missing loopback OLLAMA_HOST in %s", env)
	}
	if !strings.Contains(env, "OLLAMA_MODELS="+modelsDir) {
		t.Fatalf("missing models dir in %s", env)
	}
}

func TestDefaultServeRecordsArgsAndEnv(t *testing.T) {
	recordDir := t.TempDir()
	stub := writeServeStub(t, recordDir)
	modelsDir := filepath.Join(recordDir, "models")
	argsFile := filepath.Join(recordDir, "args.txt")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for {
			if _, err := os.Stat(argsFile); err == nil {
				break
			}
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

	r := NewRuntime(RuntimeConfig{
		BinPath:        stub,
		Host:           "127.0.0.1:11434",
		ModelsDir:      modelsDir,
		HealthCheckURL: srv.URL + "/api/tags",
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := r.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	args := waitForFile(t, filepath.Join(recordDir, "args.txt"))
	if got := strings.Split(strings.TrimSpace(string(args)), "\n"); len(got) != 1 || got[0] != "serve" {
		t.Fatalf("args = %q, want only serve", strings.TrimSpace(string(args)))
	}

	envBytes := waitForFile(t, filepath.Join(recordDir, "env.txt"))
	env := string(envBytes)
	if !strings.Contains(env, "OLLAMA_HOST=127.0.0.1:11434") {
		t.Fatalf("missing OLLAMA_HOST=127.0.0.1:11434 in %s", env)
	}
	if !strings.Contains(env, "OLLAMA_MODELS="+modelsDir) {
		t.Fatalf("missing OLLAMA_MODELS=%s in %s", modelsDir, env)
	}
	if strings.Count(env, "OLLAMA_HOST=") != 1 {
		t.Fatalf("expected a single OLLAMA_HOST, got %s", env)
	}
}

func TestDefaultServeDiscardsChildOutput(t *testing.T) {
	recordDir := t.TempDir()
	stub := writeServeStub(t, recordDir)
	modelsDir := filepath.Join(recordDir, "models")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	r := NewRuntime(RuntimeConfig{
		BinPath:   stub,
		Host:      "127.0.0.1:11434",
		ModelsDir: modelsDir,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	handle, err := defaultServe(ctx, r)
	if err != nil {
		t.Fatalf("defaultServe() error = %v", err)
	}
	t.Cleanup(func() {
		_ = handle.Shutdown(context.Background())
	})

	cmd := handle.(*execProcessHandle).cmd
	if cmd.Stdout == nil || cmd.Stdout == os.Stdout {
		t.Fatalf("stdout should be discarded, got %#v", cmd.Stdout)
	}
	if cmd.Stderr == nil || cmd.Stderr == os.Stderr {
		t.Fatalf("stderr should be discarded, got %#v", cmd.Stderr)
	}
}
