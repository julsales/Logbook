package ai

import (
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
