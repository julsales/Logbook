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

func TestAllowedChatModels_containsExactlyAllowlist(t *testing.T) {
	t.Parallel()

	want := []string{"gemma3:4b", "llama3.2:3b", "mistral:7b", "llama3.1:8b"}
	got := AllowedChatModels()
	if len(got) != len(want) {
		t.Fatalf("len(AllowedChatModels()) = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("AllowedChatModels()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	for _, id := range got {
		if err := ValidateModelID(id); err != nil {
			t.Fatalf("ValidateModelID(%q) = %v, want nil", id, err)
		}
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

