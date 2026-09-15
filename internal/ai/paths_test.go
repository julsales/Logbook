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
	want := filepath.Join(root, "ollama", "bin", "ollama")
	if runtime.GOOS == "windows" {
		want = filepath.Join(root, "ollama", "ollama.exe")
	}
	if got != want {
		t.Fatalf("DefaultOllamaBinPath() = %q, want %q", got, want)
	}
}

func TestDefaultOllamaBinPath_linuxKeepsFHSLibLookup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows Ollama loads lib/ollama next to the exe")
	}
	root := filepath.Join("/tmp", "Logbook")
	bin := DefaultOllamaBinPath(root)
	// Official Ollama on Linux dlopens ggml from dirname(exe)/../lib/ollama.
	// Flattening bin/ollama into ollama/ollama makes that lookup miss the
	// vendor libs, so pull still works and chat/summary return HTTP 500.
	got := filepath.Clean(filepath.Join(filepath.Dir(bin), "..", "lib", "ollama"))
	want := filepath.Join(root, "ollama", "lib", "ollama")
	if got != want {
		t.Fatalf("linux ollama lib lookup from %q = %q, want %q", bin, got, want)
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

func TestDiscoverOllamaBin_migratesFlattenedLinuxBinaryIntoBin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows already colocate the exe with lib/ollama")
	}
	root := t.TempDir()
	installRoot := ollamaInstallRoot(root)
	oldBin := filepath.Join(installRoot, ollamaBinaryName())
	if err := os.MkdirAll(installRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldBin, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ollamaInstallMarker(installRoot), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got := DiscoverOllamaBin(root)
	want := DefaultOllamaBinPath(root)
	if got != want {
		t.Fatalf("DiscoverOllamaBin() = %q, want migrated %q", got, want)
	}
	if !regularFileExists(want) {
		t.Fatal("flattened linux binary must move to ollama/bin/ollama")
	}
	if regularFileExists(oldBin) {
		t.Fatal("flattened linux binary must not remain at ollama/ollama")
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
	if err := os.WriteFile(ollamaInstallMarker(ollamaInstallRoot(root)), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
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
