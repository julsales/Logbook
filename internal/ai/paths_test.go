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
	if err := os.WriteFile(ollamaInstallMarker(filepath.Dir(bundled)), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := DiscoverOllamaBin(root)
	if got != bundled {
		t.Fatalf("DiscoverOllamaBin() = %q, want bundled %q", got, bundled)
	}
}

func TestDiscoverOllamaBin_ignoresIncompleteInstall(t *testing.T) {
	root := t.TempDir()
	bundled := DefaultOllamaBinPath(root)
	if err := os.MkdirAll(filepath.Dir(bundled), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bundled, []byte("partial"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := DiscoverOllamaBin(root)
	if got != "" {
		t.Fatalf("DiscoverOllamaBin() = %q, want empty for a binary without the install marker", got)
	}
}

func TestDiscoverOllamaBin_ignoresPATHAndWellKnownInstalls(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	got := DiscoverOllamaBin(t.TempDir())
	if got != "" {
		t.Fatalf("DiscoverOllamaBin() = %q, want empty when bundled binary is missing", got)
	}
}

func TestDiscoverOllamaBin_rejectsBundledSymlink(t *testing.T) {
	root := t.TempDir()
	bundled := DefaultOllamaBinPath(root)
	if err := os.MkdirAll(filepath.Dir(bundled), 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "ollama")
	if err := os.WriteFile(outside, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, bundled); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	got := DiscoverOllamaBin(root)
	if got != "" {
		t.Fatalf("DiscoverOllamaBin() = %q, want empty for bundled symlink", got)
	}
}
