package ai

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultOllamaBinPath(t *testing.T) {
	root := filepath.Join("/tmp", "Logbook")
	got := DefaultOllamaBinPath(root)
	want := filepath.Join(root, "ollama", "ollama")
	if runtime.GOOS == "windows" {
		want = filepath.Join(root, "ollama", "ollama.exe")
	}
	if got != want {
		t.Fatalf("DefaultOllamaBinPath() = %q, want %q", got, want)
	}
}

func TestDefaultModelsDir(t *testing.T) {
	root := filepath.Join("/tmp", "Logbook")
	got := DefaultModelsDir(root)
	want := filepath.Join(root, "models")
	if got != want {
		t.Fatalf("DefaultModelsDir() = %q, want %q", got, want)
	}
}

func TestDiscoverOllamaBin_prefersBundledBinary(t *testing.T) {
	root := t.TempDir()
	bundled := DefaultOllamaBinPath(root)
	if err := os.MkdirAll(filepath.Dir(bundled), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bundled, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := DiscoverOllamaBin(root)
	if got != bundled {
		t.Fatalf("DiscoverOllamaBin() = %q, want bundled %q", got, bundled)
	}
}
