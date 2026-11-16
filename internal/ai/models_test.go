package ai

import (
	"errors"
	"testing"
)

func TestValidateModelID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{name: "chat gemma3:4b", id: "gemma3:4b"},
		{name: "chat llama3.2:3b", id: "llama3.2:3b"},
		{name: "chat mistral:7b", id: "mistral:7b"},
		{name: "chat llama3.1:8b", id: "llama3.1:8b"},
		{name: "chat qwen3:4b", id: "qwen3:4b"},
		{name: "chat qwen3:8b", id: "qwen3:8b"},
		{name: "chat qwen3:14b", id: "qwen3:14b"},
		{name: "chat qwen3:30b", id: "qwen3:30b"},
		{name: "chat qwen2.5:3b", id: "qwen2.5:3b"},
		{name: "chat qwen2.5:7b", id: "qwen2.5:7b"},
		{name: "chat qwen2.5:14b", id: "qwen2.5:14b"},
		{name: "chat qwen3:1.7b", id: "qwen3:1.7b"},
		{name: "embed nomic-embed-text", id: "nomic-embed-text"},
		{name: "empty", id: "", wantErr: ErrUnknownModel},
		{name: "whitespace", id: "   ", wantErr: ErrUnknownModel},
		{name: "unknown", id: "phi3:mini", wantErr: ErrUnknownModel},
		{name: "gguf extension", id: "model.gguf", wantErr: ErrUnknownModel},
		{name: "http url", id: "http://evil.com/model", wantErr: ErrUnknownModel},
		{name: "https url", id: "https://evil.com/model", wantErr: ErrUnknownModel},
		{name: "file url", id: "file:///tmp/model", wantErr: ErrUnknownModel},
		{name: "arbitrary scheme", id: "custom://model", wantErr: ErrUnknownModel},
		{name: "http substring", id: "http-model", wantErr: ErrUnknownModel},
		{name: "https substring", id: "prefix-https-suffix", wantErr: ErrUnknownModel},
		{name: "file colon prefix", id: "file:local", wantErr: ErrUnknownModel},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateModelID(tt.id)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateModelID(%q) = %v, want nil", tt.id, err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateModelID(%q) = %v, want %v", tt.id, err, tt.wantErr)
			}
		})
	}
}

func TestValidateModelID_rejectsDisallowedSubstringsBeforeAllowlist(t *testing.T) {
	t.Parallel()

	// Even if a string looked like an allowlisted ID, dangerous substrings win.
	bad := "gemma3:4b.gguf"
	if err := ValidateModelID(bad); !errors.Is(err, ErrUnknownModel) {
		t.Fatalf("ValidateModelID(%q) = %v, want ErrUnknownModel", bad, err)
	}
}

func TestAllowedChatModels_matchesCatalog(t *testing.T) {
	t.Parallel()

	got := AllowedChatModels()
	catalog := ChatCatalog()
	if len(got) != len(catalog) {
		t.Fatalf("len(AllowedChatModels()) = %d, want catalog %d (%v)", len(got), len(catalog), got)
	}
	seen := map[string]struct{}{}
	for _, id := range got {
		seen[id] = struct{}{}
		if err := ValidateModelID(id); err != nil {
			t.Fatalf("ValidateModelID(%q) = %v, want nil", id, err)
		}
		if _, ok := catalogEntry(id); !ok {
			t.Fatalf("AllowedChatModels includes %q missing from catalog", id)
		}
	}
	for _, entry := range catalog {
		if _, ok := seen[entry.ID]; !ok {
			t.Fatalf("catalog id %q missing from AllowedChatModels", entry.ID)
		}
	}
	if len(got) < 8 {
		t.Fatalf("catalog too small to be dynamic: %v", got)
	}
}

func TestEmbedModel_isNomic(t *testing.T) {
	t.Parallel()

	if EmbedModel != "nomic-embed-text" {
		t.Fatalf("EmbedModel = %q, want nomic-embed-text", EmbedModel)
	}
	if err := ValidateModelID(EmbedModel); err != nil {
		t.Fatalf("ValidateModelID(EmbedModel) = %v, want nil", err)
	}
}

func TestAllowModelAddsAnAuxiliaryModelButNeverAURL(t *testing.T) {
	const id = "hf.co/example/aux-model:Q4_K_M"
	if err := ValidateModelID(id); err == nil {
		t.Fatalf("%s allowed before registration", id)
	}
	if err := AllowModel(id); err != nil {
		t.Fatalf("AllowModel() error = %v", err)
	}
	if err := ValidateModelID(id); err != nil {
		t.Fatalf("ValidateModelID() after AllowModel = %v", err)
	}
	for _, bad := range []string{"", "https://evil.test/m", "model.gguf", "file:/tmp/m"} {
		if err := AllowModel(bad); err == nil {
			t.Fatalf("AllowModel(%q) error = nil", bad)
		}
	}
	for _, chat := range AllowedChatModels() {
		if chat == id {
			t.Fatal("an auxiliary model must not join the chat model catalog")
		}
	}
}
