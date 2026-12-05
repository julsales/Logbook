package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestVersionOlder(t *testing.T) {
	cases := []struct {
		version   string
		older, ok bool
	}{
		{"0.5.7", true, true},
		{"0.6.6", true, true},
		{"0.6.7", false, true},
		{"v0.6.7", false, true},
		{"0.6.7-rc1", true, true},
		{"0.5.7-rc1", true, true},
		{"0.6.8-rc0", false, true},
		{"0.12.3", false, true},
		{"1.0", false, true},
		{"0.34.0+build", false, true},
		{"", false, false},
		{"garbage", false, false},
		{"0.x.1", false, false},
	}
	for _, tc := range cases {
		older, ok := versionOlder(tc.version, MinOllamaVersion)
		if older != tc.older || ok != tc.ok {
			t.Errorf("versionOlder(%q) = %v, %v; want %v, %v", tc.version, older, ok, tc.older, tc.ok)
		}
	}
	if older, ok := versionOlder(bundledOllamaVersion, MinOllamaVersion); !ok || older {
		t.Fatalf("bundled Ollama %s must meet the minimum %s", bundledOllamaVersion, MinOllamaVersion)
	}
}

// systemOllama serves /api/tags and /api/version like an Ollama the app
// finds already running. version "" answers 404.
func systemOllama(t *testing.T, version string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_, _ = io.WriteString(w, `{"models":[]}`)
		case "/api/version":
			if version == "" {
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"version": version})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func startReused(t *testing.T, srv *httptest.Server) *Runtime {
	t.Helper()
	rt := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			t.Fatal("a reused Ollama must not be replaced by the bundled one")
			return nil, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	return rt
}

func TestStart_reusedOllamaVersionStatus(t *testing.T) {
	cases := []struct {
		version           string
		checked, outdated bool
	}{
		{"0.5.7", true, true},
		{"0.5.7-rc1", true, true},
		{MinOllamaVersion, true, false},
		{"0.12.3", true, false},
		{"", false, false},
		{"not-a-version", false, false},
		// An Ollama built from source reports 0.0.0: unknown, not outdated.
		{"0.0.0", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.version, func(t *testing.T) {
			rt := startReused(t, systemOllama(t, tc.version))
			got := rt.VersionStatus()
			if got.Checked != tc.checked || got.Outdated != tc.outdated || got.Minimum != MinOllamaVersion {
				t.Fatalf("VersionStatus() = %+v, want checked %v outdated %v", got, tc.checked, tc.outdated)
			}
			if tc.checked && got.Version != tc.version {
				t.Fatalf("version = %q, want %q", got.Version, tc.version)
			}
			if !rt.Ready() {
				t.Fatal("an outdated Ollama is still used")
			}
		})
	}
}

func TestStart_ownedOllamaIsNotVersionChecked(t *testing.T) {
	var versionAsked bool
	var serving bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			if !serving {
				http.Error(w, "down", http.StatusServiceUnavailable)
				return
			}
			_, _ = io.WriteString(w, `{"models":[]}`)
		case "/api/version":
			versionAsked = true
			_, _ = io.WriteString(w, `{"version":"0.1.0"}`)
		}
	}))
	t.Cleanup(srv.Close)
	rt := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			serving = true
			return &noopProcessHandle{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if versionAsked || rt.VersionStatus().Checked {
		t.Fatalf("the app's own Ollama was version checked: %+v", rt.VersionStatus())
	}
}

// Startup can fail (Ollama not running yet); the user then starts an old
// Ollama and downloads a model. That later start must still be announced,
// once per version.
func TestStartForPull_announcesAnOutdatedOllamaFoundAfterStartupFailed(t *testing.T) {
	var up atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		switch r.URL.Path {
		case "/api/tags":
			_, _ = io.WriteString(w, `{"models":[]}`)
		case "/api/version":
			_, _ = io.WriteString(w, `{"version":"0.5.7"}`)
		}
	}))
	t.Cleanup(srv.Close)
	rt := NewRuntime(RuntimeConfig{
		Host:               "127.0.0.1:11434",
		HealthCheckURL:     srv.URL + "/api/tags",
		HTTPClient:         srv.Client(),
		HealthPollInterval: 10 * time.Millisecond,
		HealthTimeout:      50 * time.Millisecond,
		EnsureBinary: func(context.Context, string, func(InstallProgress)) (string, error) {
			return "", errors.New("no engine")
		},
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			return nil, errors.New("no engine")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	var announced []OllamaVersionStatus
	rt.SetOutdatedHook(func(s OllamaVersionStatus) { announced = append(announced, s) })

	if err := rt.Start(context.Background()); err == nil {
		t.Fatal("Start() with no Ollama running = nil, want an error")
	}
	up.Store(true)
	for i := 0; i < 2; i++ {
		if err := rt.StartForPull(context.Background(), nil); err != nil {
			t.Fatalf("StartForPull() error = %v", err)
		}
		_ = rt.Shutdown(context.Background())
	}
	if len(announced) != 1 || announced[0].Version != "0.5.7" || !announced[0].Outdated {
		t.Fatalf("announced = %+v, want the outdated version once", announced)
	}
}

func TestStart_doesNotAnnounceASupportedOllama(t *testing.T) {
	srv := systemOllama(t, "0.12.3")
	rt := NewRuntime(RuntimeConfig{Host: "127.0.0.1:11434", HealthCheckURL: srv.URL + "/api/tags", HTTPClient: srv.Client()}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	called := false
	rt.SetOutdatedHook(func(OllamaVersionStatus) { called = true })
	if err := rt.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if called {
		t.Fatal("a supported Ollama was announced as outdated")
	}
}

func TestStart_versionCheckDoesNotFollowRedirectsOffTheOllamaHost(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("redirected version request reached %s", r.URL.Path)
		_ = json.NewEncoder(w).Encode(map[string]string{"version": "0.1.0"})
	}))
	t.Cleanup(other.Close)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/version" {
			http.Redirect(w, r, other.URL+"/api/version", http.StatusFound)
			return
		}
		_, _ = io.WriteString(w, `{"models":[]}`)
	}))
	t.Cleanup(srv.Close)

	if got := startReused(t, srv).VersionStatus(); got.Checked || got.Outdated {
		t.Fatalf("VersionStatus() = %+v, want unchecked after a redirect", got)
	}
}
