package studytoolseval

import (
	"net/http"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/testing/loopback"
)

func TestDiscoverModelsReportsMissingAllowlistedChatModel(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:8b"}]}`))
	}))

	got, err := DiscoverModels(t.Context(), srv.URL, srv.Client(), ai.Hardware{VRAMGB: 8, RAMGB: 16})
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

	got, err := DiscoverModels(t.Context(), srv.URL, srv.Client(), ai.Hardware{VRAMGB: 8, RAMGB: 16})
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
	if _, err := DiscoverModels(t.Context(), "http://localhost:11434", http.DefaultClient, ai.Hardware{}); err == nil {
		t.Fatal("DiscoverModels() error = nil, want literal loopback rejection")
	}
}

func TestDiscoverModelsRejectsMissingModelsArray(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	if _, err := DiscoverModels(t.Context(), srv.URL, srv.Client(), ai.Hardware{VRAMGB: 8, RAMGB: 16}); err == nil {
		t.Fatal("DiscoverModels() error = nil, want malformed tags response rejection")
	}
}

func TestDiscoverModelsFiltersModelsIncompatibleWithGPU(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:30b"},{"name":"qwen3:14b"},{"name":"qwen3:8b"},{"name":"gemma3:4b"}]}`))
	}))

	got, err := DiscoverModels(t.Context(), srv.URL, srv.Client(), ai.Hardware{VRAMGB: 8, RAMGB: 16})
	if err != nil {
		t.Fatalf("DiscoverModels() error = %v", err)
	}
	if len(got.Installed) != 2 || got.Installed[0] != "gemma3:4b" || got.Installed[1] != "qwen3:8b" {
		t.Fatalf("Installed = %#v, want models that fit 8GB VRAM", got.Installed)
	}
	reasons := skippedReasons(got.Skipped)
	if reasons["qwen3:30b"] != "hardware_incompatible" || reasons["qwen3:14b"] != "hardware_incompatible" {
		t.Fatalf("Skipped = %#v, want oversized installed models marked hardware_incompatible", got.Skipped)
	}
}

func TestDiscoverModelsFiltersModelsIncompatibleWithCPUOnly(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:8b"},{"name":"gemma3:4b"}]}`))
	}))

	got, err := DiscoverModels(t.Context(), srv.URL, srv.Client(), ai.Hardware{RAMGB: 12})
	if err != nil {
		t.Fatalf("DiscoverModels() error = %v", err)
	}
	if len(got.Installed) != 1 || got.Installed[0] != "gemma3:4b" {
		t.Fatalf("Installed = %#v, want only the model that fits CPU memory", got.Installed)
	}
	if reasons := skippedReasons(got.Skipped); reasons["qwen3:8b"] != "hardware_incompatible" {
		t.Fatalf("Skipped = %#v, want qwen3:8b hardware_incompatible", got.Skipped)
	}
}

func TestDiscoverModelsReportsNoCompatibleModels(t *testing.T) {
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:1.7b"},{"name":"gemma3:4b"}]}`))
	}))

	got, err := DiscoverModels(t.Context(), srv.URL, srv.Client(), ai.Hardware{VRAMGB: 1})
	if err != nil {
		t.Fatalf("DiscoverModels() error = %v", err)
	}
	if len(got.Installed) != 0 {
		t.Fatalf("Installed = %#v, want no models on insufficient hardware", got.Installed)
	}
	reasons := skippedReasons(got.Skipped)
	if reasons["qwen3:1.7b"] != "hardware_incompatible" || reasons["gemma3:4b"] != "hardware_incompatible" {
		t.Fatalf("Skipped = %#v, want all installed models marked hardware_incompatible", got.Skipped)
	}
}

func skippedReasons(skipped []SkippedModel) map[string]string {
	reasons := make(map[string]string, len(skipped))
	for _, model := range skipped {
		reasons[model.Name] = model.Reason
	}
	return reasons
}
