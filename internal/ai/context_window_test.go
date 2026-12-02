package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"logbook/internal/testing/dbtest"
)

func TestAutoContextTokens_fitsTheKVCacheNextToTheModel(t *testing.T) {
	cases := []struct {
		name  string
		model string
		hw    Hardware
		want  int
	}{
		// 6 GB GPU: 6 - 2.0 weights - 1.0 overhead = 3 GB; 32k x 112 KiB = 3.5 GiB does not fit, 16k does.
		{"llama3.2 on 6 GB", "llama3.2:3b", Hardware{VRAMGB: 6, RAMGB: 16}, 16384},
		{"qwen3:4b on 6 GB", "qwen3:4b", Hardware{VRAMGB: 6, RAMGB: 16}, 16384},
		{"llama3.2 on 16 GB", "llama3.2:3b", Hardware{VRAMGB: 16, RAMGB: 32}, 32768},
		{"qwen3:1.7b on 16 GB stays at the Auto cap", "qwen3:1.7b", Hardware{VRAMGB: 16}, 32768},
		{"qwen3:8b barely fits a 6 GB GPU", "qwen3:8b", Hardware{VRAMGB: 6}, MinContextTokens},
		{"CPU only is capped", "llama3.2:3b", Hardware{RAMGB: 64}, 16384},
		{"CPU with little RAM", "llama3.2:3b", Hardware{RAMGB: 8}, MinContextTokens},
		{"no hardware reading", "llama3.2:3b", Hardware{}, MinContextTokens},
		{"unknown model", "hf.co/someone/model:Q4_K_M", Hardware{VRAMGB: 24}, MinContextTokens},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := AutoContextTokens(tc.model, tc.hw); got != tc.want {
				t.Fatalf("AutoContextTokens(%s, %+v) = %d, want %d", tc.model, tc.hw, got, tc.want)
			}
		})
	}
}

func TestResolveContextTokens_userChoiceIsCappedByTheModel(t *testing.T) {
	hw := Hardware{VRAMGB: 6}
	if got := ResolveContextTokens(0, "llama3.2:3b", hw); got != 16384 {
		t.Fatalf("Auto = %d, want 16384", got)
	}
	if got := ResolveContextTokens(65536, "llama3.2:3b", hw); got != 65536 {
		t.Fatalf("64k on llama3.2 = %d, want 65536 (the model supports 128k)", got)
	}
	if got := ResolveContextTokens(65536, "qwen3:4b", hw); got != 32768 {
		t.Fatalf("64k on qwen3:4b = %d, want the model's 32768", got)
	}
}

func TestContextChoice_roundTripsAndRejectsUnknownSizes(t *testing.T) {
	db := dbtest.NewWorkspace(t).DB()
	if got, err := LoadContextChoice(db); err != nil || got != 0 {
		t.Fatalf("LoadContextChoice() = %d, %v; want Auto", got, err)
	}
	if err := SaveContextChoice(db, 32768); err != nil {
		t.Fatalf("SaveContextChoice() error = %v", err)
	}
	if got, _ := LoadContextChoice(db); got != 32768 {
		t.Fatalf("LoadContextChoice() = %d, want 32768", got)
	}
	if err := SaveContextChoice(db, 12345); err == nil {
		t.Fatal("SaveContextChoice(12345) error = nil, want rejection")
	}
	if err := SaveContextChoice(db, 0); err != nil {
		t.Fatalf("SaveContextChoice(Auto) error = %v", err)
	}
	if got, _ := LoadContextChoice(db); got != 0 {
		t.Fatalf("LoadContextChoice() = %d after Auto, want 0", got)
	}
}

func TestChatClient_sendsTheContextWindowItResolvesForTheModel(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			writeTestOllamaTags(w)
			return
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		_, _ = io.WriteString(w, testOllamaReply("ok"))
	}))
	t.Cleanup(srv.Close)

	var asked string
	client := testStreamClient(srv)
	client.ContextTokens = func(modelID string) int { asked = modelID; return 16384 }
	if _, err := client.Complete(context.Background(), "llama3.2:3b", "note"); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	options, _ := captured["options"].(map[string]any)
	if asked != "llama3.2:3b" || options["num_ctx"] != float64(16384) {
		t.Fatalf("num_ctx = %v for %q, want 16384 for llama3.2:3b", options["num_ctx"], asked)
	}

	client.ContextTokens = func(string) int { return 2048 }
	if _, err := client.Complete(context.Background(), "llama3.2:3b", "note"); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	options, _ = captured["options"].(map[string]any)
	if options["num_ctx"] != float64(MinContextTokens) {
		t.Fatalf("num_ctx = %v, want at least %d", options["num_ctx"], MinContextTokens)
	}
}
