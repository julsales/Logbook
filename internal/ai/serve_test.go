package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"logbook/internal/platform"
)

// unusedLoopbackHost returns a loopback address with no listener, so Start
// cannot reuse an Ollama already running on the default port and must
// validate the binary.
func unusedLoopbackHost(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve loopback port: %v", err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatalf("release loopback port: %v", err)
	}
	return addr
}

func setupIsolatedAppData(t *testing.T) string {
	t.Helper()
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	appData, err := platform.AppDataPath()
	if err != nil {
		t.Fatalf("AppDataPath() error = %v", err)
	}
	return appData
}

func writeServeStub(t *testing.T, recordDir string) (binPath, modelsDir string) {
	t.Helper()

	appData := setupIsolatedAppData(t)
	binPath = DefaultOllamaBinPath(appData)
	modelsDir = DefaultModelsDir(appData)
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		t.Fatalf("mkdir models dir: %v", err)
	}

	argsFile := filepath.Join(recordDir, "args.txt")
	envFile := filepath.Join(recordDir, "env.txt")
	ldFile := filepath.Join(recordDir, "ld.txt")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$@\" > '" + argsFile + "'\n" +
		"env | grep '^OLLAMA_' | sort > '" + envFile + "'\n" +
		"env | grep '^LD_LIBRARY_PATH=' > '" + ldFile + "'\n" +
		"exec sleep 60\n"
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatalf("write stub script: %v", err)
	}
	return binPath, modelsDir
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
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell stub and process semantics")
	}
	recordDir := t.TempDir()
	stub, modelsDir := writeServeStub(t, recordDir)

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
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell stub and process semantics")
	}
	t.Setenv("OLLAMA_HOST", "0.0.0.0:11434")
	t.Setenv("OLLAMA_MODELS", "/tmp/untrusted-models")

	recordDir := t.TempDir()
	stub, modelsDir := writeServeStub(t, recordDir)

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

func TestDefaultServePrependsLinuxVendorLibraryPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows Ollama loads vendor libs next to the exe")
	}
	t.Setenv("LD_LIBRARY_PATH", "/opt/host-libs")

	recordDir := t.TempDir()
	stub, modelsDir := writeServeStub(t, recordDir)
	libDir := filepath.Clean(filepath.Join(filepath.Dir(stub), "..", "lib", "ollama"))
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}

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

	envBytes := waitForFile(t, filepath.Join(recordDir, "ld.txt"))
	got := strings.TrimSpace(string(envBytes))
	wantPrefix := "LD_LIBRARY_PATH=" + libDir + ":"
	if !strings.HasPrefix(got, wantPrefix) || !strings.Contains(got, "/opt/host-libs") {
		t.Fatalf("child LD_LIBRARY_PATH = %q, want prefix %q and inherited host libs", got, wantPrefix)
	}
}

func TestDefaultServeRecordsArgsAndEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell stub and process semantics")
	}
	recordDir := t.TempDir()
	stub, modelsDir := writeServeStub(t, recordDir)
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
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell stub and process semantics")
	}
	recordDir := t.TempDir()
	stub, modelsDir := writeServeStub(t, recordDir)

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

func TestDefaultServeRestrictsAppDataPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell stub and process semantics")
	}
	recordDir := t.TempDir()
	stub, modelsDir := writeServeStub(t, recordDir)
	binDir := filepath.Dir(stub)
	if err := os.Chmod(stub, 0o777); err != nil {
		t.Fatalf("chmod stub: %v", err)
	}
	if err := os.Chmod(binDir, 0o777); err != nil {
		t.Fatalf("chmod bin dir: %v", err)
	}
	if err := os.Chmod(modelsDir, 0o777); err != nil {
		t.Fatalf("chmod models dir: %v", err)
	}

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

	for _, path := range []string{binDir, modelsDir} {
		ok, restrictErr := platform.IsRestrictedToCurrentUser(path)
		if restrictErr != nil {
			t.Fatalf("IsRestrictedToCurrentUser(%s) error = %v", path, restrictErr)
		}
		if !ok {
			t.Fatalf("%s is not restricted to the current user", path)
		}
	}

	info, err := os.Stat(stub)
	if err != nil {
		t.Fatalf("stat stub: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("binary perm = %04o, want 0700", perm)
	}
}

func TestDefaultServeRejectsWildcardBind(t *testing.T) {
	recordDir := t.TempDir()
	stub, modelsDir := writeServeStub(t, recordDir)

	r := NewRuntime(RuntimeConfig{
		BinPath:   stub,
		Host:      "0.0.0.0:11434",
		ModelsDir: modelsDir,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	handle, err := defaultServe(context.Background(), r)
	if handle != nil {
		t.Cleanup(func() { _ = handle.Shutdown(context.Background()) })
	}
	if err == nil {
		t.Fatal("expected error for 0.0.0.0 bind")
	}
	if !errors.Is(err, ErrWildcardBind) {
		t.Fatalf("expected ErrWildcardBind, got %v", err)
	}
}

func TestDefaultServeRejectsBinPathSymlink(t *testing.T) {
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	target, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test binary: %v", err)
	}
	if err := os.Symlink(target, binPath); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	modelsDir := DefaultModelsDir(appData)
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		t.Fatalf("mkdir models dir: %v", err)
	}

	r := NewRuntime(RuntimeConfig{
		BinPath:   binPath,
		Host:      "127.0.0.1:11434",
		ModelsDir: modelsDir,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	handle, err := defaultServe(context.Background(), r)
	if handle != nil {
		t.Cleanup(func() { _ = handle.Shutdown(context.Background()) })
	}
	if err == nil {
		t.Fatal("expected error for symlink BinPath")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
}

func TestStartRejectsBinPathSymlink(t *testing.T) {
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	target, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test binary: %v", err)
	}
	if err := os.Symlink(target, binPath); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	r := NewRuntime(RuntimeConfig{
		BinPath:   binPath,
		Host:      unusedLoopbackHost(t),
		ModelsDir: DefaultModelsDir(appData),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err = r.Start(context.Background())
	if err == nil {
		t.Cleanup(func() { _ = r.Shutdown(context.Background()) })
		t.Fatal("expected error for symlink BinPath")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
	if r.Ready() {
		t.Fatal("runtime should not be ready after symlink rejection")
	}
}

func TestStartRejectsBinPathNotDesignatedOllama(t *testing.T) {
	appData := setupIsolatedAppData(t)
	ollamaDir := filepath.Dir(DefaultOllamaBinPath(appData))
	if err := os.MkdirAll(ollamaDir, 0o755); err != nil {
		t.Fatalf("mkdir ollama dir: %v", err)
	}
	imposter := filepath.Join(ollamaDir, "not-ollama")
	if err := os.WriteFile(imposter, []byte("#!/bin/sh\nexec sleep 60\n"), 0o755); err != nil {
		t.Fatalf("write imposter binary: %v", err)
	}
	modelsDir := DefaultModelsDir(appData)
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		t.Fatalf("mkdir models dir: %v", err)
	}

	r := NewRuntime(RuntimeConfig{
		BinPath:   imposter,
		Host:      unusedLoopbackHost(t),
		ModelsDir: modelsDir,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if err == nil {
		t.Cleanup(func() { _ = r.Shutdown(context.Background()) })
		t.Fatal("expected error for BinPath that is not the bundled ollama binary")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
	if r.Ready() {
		t.Fatal("runtime should not be ready after unexpected BinPath rejection")
	}
}

func TestStartRejectsBinPathOutsideAppData(t *testing.T) {
	appData := setupIsolatedAppData(t)
	outside, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test binary: %v", err)
	}

	r := NewRuntime(RuntimeConfig{
		BinPath:   outside,
		Host:      unusedLoopbackHost(t),
		ModelsDir: DefaultModelsDir(appData),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err = r.Start(context.Background())
	if err == nil {
		t.Cleanup(func() { _ = r.Shutdown(context.Background()) })
		t.Fatal("expected error for BinPath outside app-data")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
	if r.Ready() {
		t.Fatal("runtime should not be ready after outside BinPath rejection")
	}
}

func TestStartRejectsNonRegularBinPath(t *testing.T) {
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(binPath, 0o755); err != nil {
		t.Fatalf("mkdir BinPath as directory: %v", err)
	}

	r := NewRuntime(RuntimeConfig{
		BinPath:   binPath,
		Host:      unusedLoopbackHost(t),
		ModelsDir: DefaultModelsDir(appData),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if err == nil {
		t.Cleanup(func() { _ = r.Shutdown(context.Background()) })
		t.Fatal("expected error for non-regular BinPath")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("expected ErrBinaryRejected, got %v", err)
	}
}

func TestStartRejectsModelsDirSymlinkEscape(t *testing.T) {
	recordDir := t.TempDir()
	stub, _ := writeServeStub(t, recordDir)
	outside := t.TempDir()
	appData := filepath.Dir(filepath.Dir(stub))
	modelsLink := DefaultModelsDir(appData)
	if err := os.RemoveAll(modelsLink); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("remove models dir: %v", err)
	}
	if err := os.Symlink(outside, modelsLink); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	r := NewRuntime(RuntimeConfig{
		BinPath:   stub,
		Host:      unusedLoopbackHost(t),
		ModelsDir: modelsLink,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := r.Start(context.Background())
	if err == nil {
		t.Cleanup(func() { _ = r.Shutdown(context.Background()) })
		t.Fatal("expected error for ModelsDir symlink escape")
	}
	if !errors.Is(err, ErrModelsDirRejected) {
		t.Fatalf("expected ErrModelsDirRejected, got %v", err)
	}
	if r.Ready() {
		t.Fatal("runtime should not be ready after ModelsDir escape rejection")
	}
}

func TestRejectedBinaryLogsOmitHomePaths(t *testing.T) {
	appData := setupIsolatedAppData(t)
	outside, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test binary: %v", err)
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	r := NewRuntime(RuntimeConfig{
		BinPath:   outside,
		Host:      unusedLoopbackHost(t),
		ModelsDir: DefaultModelsDir(appData),
	}, logger)

	_ = r.Start(context.Background())
	out := buf.String()
	if !strings.Contains(out, "ollama binary rejected") {
		t.Fatalf("expected ollama binary rejected log, got %s", out)
	}
	home, homeErr := os.UserHomeDir()
	if homeErr == nil && home != "" && strings.Contains(out, home) {
		t.Fatalf("log leaked home directory %q: %s", home, out)
	}
	if strings.Contains(out, appData) {
		t.Fatalf("log leaked app-data path: %s", out)
	}
	if strings.Contains(out, outside) {
		t.Fatalf("log leaked binary path: %s", out)
	}
}
