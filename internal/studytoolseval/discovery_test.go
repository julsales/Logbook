package studytoolseval

import (
	"net/http"
	"testing"

	"logbook/internal/testing/loopback"
)

func TestDiscoverModelsReportsMissingAllowlistedChatModel(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:8b"}]}`))
	}))

	got, err := DiscoverModels(t.Context(), srv.URL, srv.Client())
	if err != nil {
		t.Fatalf("DiscoverModels() error = %v", err)
	}
	for _, skipped := range got.Skipped {
		if skipped.Name == "qwen3:30b" {
			if skipped.Reason != "not_installed" {
				t.Fatalf("qwen3:30b skip reason = %q, want not_installed", skipped.Reason)
			}
			return
		}
	}
	t.Fatalf("Skipped = %#v, want missing qwen3:30b reported as not_installed", got.Skipped)
}

func TestDiscoverModelsAllowlistedAndReportsEmbeddingSkip(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Fatalf("path = %q, want /api/tags", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[{"name":"gemma3:4b"},{"name":"nomic-embed-text"},{"name":"private-model:latest"},{"name":"qwen3:8b"}]}`))
	}))

	got, err := DiscoverModels(t.Context(), srv.URL, srv.Client())
	if err != nil {
		t.Fatalf("DiscoverModels() error = %v", err)
	}
	if len(got.Installed) != 2 || got.Installed[0] != "gemma3:4b" || got.Installed[1] != "qwen3:8b" {
		t.Fatalf("Installed = %#v, want sorted allowlisted chat models", got.Installed)
	}
	var reasons = make(map[string]string, len(got.Skipped))
	for _, skipped := range got.Skipped {
		reasons[skipped.Name] = skipped.Reason
	}
	if reasons["nomic-embed-text"] != "embedding_only" || reasons["private-model:latest"] != "not_allowlisted" {
		t.Fatalf("Skipped = %#v, want embedding and non-allowlisted entries", got.Skipped)
	}
}

func TestDiscoverModelsRejectsNonLiteralLoopback(t *testing.T) {
	if _, err := DiscoverModels(t.Context(), "http://localhost:11434", http.DefaultClient); err == nil {
		t.Fatal("DiscoverModels() error = nil, want literal loopback rejection")
	}
}

func TestDiscoverModelsRejectsMissingModelsArray(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	if _, err := DiscoverModels(t.Context(), srv.URL, srv.Client()); err == nil {
		t.Fatal("DiscoverModels() error = nil, want malformed tags response rejection")
	}
}
