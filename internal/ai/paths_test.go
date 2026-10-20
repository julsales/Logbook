package ai

import (
	"errors"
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

func TestDiscoverOllamaBin_repairsNonExecutableVendorBinaries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not rely on Unix executable bits")
	}
	root := t.TempDir()
	bin := DefaultOllamaBinPath(root)
	if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("stub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ollamaInstallMarker(ollamaInstallRoot(root)), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	libDir := bundledOllamaLibDir(bin)
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	elfStub := append([]byte{0x7f, 'E', 'L', 'F'}, []byte("rest")...)
	helper := filepath.Join(libDir, "llama-server")
	if err := os.WriteFile(helper, elfStub, 0o600); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(libDir, "libggml.so")
	if err := os.WriteFile(shared, elfStub, 0o600); err != nil {
		t.Fatal(err)
	}
	text := filepath.Join(libDir, "GO_LICENSE")
	if err := os.WriteFile(text, []byte("license"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := DiscoverOllamaBin(root); got != bin {
		t.Fatalf("DiscoverOllamaBin() = %q, want %q", got, bin)
	}

	if info, err := os.Stat(helper); err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("llama-server was not repaired to executable: info=%v err=%v", info, err)
	}
	if info, err := os.Stat(shared); err != nil || info.Mode().Perm()&0o111 != 0 {
		t.Fatalf("shared library should stay non-executable: info=%v err=%v", info, err)
	}
	if info, err := os.Stat(text); err != nil || info.Mode().Perm()&0o111 != 0 {
		t.Fatalf("license text should stay non-executable: info=%v err=%v", info, err)
	}
}

func TestDiscoverOllamaBin_repairsMissingVendorSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use SONAME symlinks")
	}
	root := t.TempDir()
	bin := DefaultOllamaBinPath(root)
	if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("stub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ollamaInstallMarker(ollamaInstallRoot(root)), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	libDir := bundledOllamaLibDir(bin)
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libllama.so.0.3.0"), []byte("lib"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libllama-server-impl.so"), []byte("lib"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := DiscoverOllamaBin(root); got != bin {
		t.Fatalf("DiscoverOllamaBin() = %q, want %q", got, bin)
	}

	link := filepath.Join(libDir, "libllama.so.0")
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("SONAME symlink missing: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("libllama.so.0 mode = %v, want a symlink", info.Mode())
	}
	target, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	if target != "libllama.so.0.3.0" {
		t.Fatalf("symlink target = %q, want libllama.so.0.3.0", target)
	}
	if _, err := os.Lstat(filepath.Join(libDir, "libllama-server-impl.so.1")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unversioned library must not gain a symlink")
	}
}

func TestDiscoverOllamaBin_replacesBrokenVendorSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use SONAME symlinks")
	}

	for _, tc := range []struct {
		name  string
		setup func(libDir, link string) error
	}{
		{
			name: "dangling",
			setup: func(libDir, link string) error {
				return os.Symlink("missing-lib", link)
			},
		},
		{
			name: "wrong target",
			setup: func(libDir, link string) error {
				if err := os.WriteFile(filepath.Join(libDir, "libllama.so.9.9.9"), []byte("other"), 0o600); err != nil {
					return err
				}
				return os.Symlink("libllama.so.9.9.9", link)
			},
		},
		{
			name: "regular file occupies SONAME path",
			setup: func(libDir, link string) error {
				return os.WriteFile(link, []byte("stale"), 0o600)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bin := DefaultOllamaBinPath(root)
			if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(bin, []byte("stub"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(ollamaInstallMarker(ollamaInstallRoot(root)), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			libDir := bundledOllamaLibDir(bin)
			if err := os.MkdirAll(libDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(libDir, "libllama.so.0.3.0"), []byte("lib"), 0o600); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(libDir, "libllama.so.0")
			if err := tc.setup(libDir, link); err != nil {
				t.Fatal(err)
			}

			if got := DiscoverOllamaBin(root); got != bin {
				t.Fatalf("DiscoverOllamaBin() = %q, want %q", got, bin)
			}

			info, err := os.Lstat(link)
			if err != nil {
				t.Fatalf("SONAME symlink missing: %v", err)
			}
			if info.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("libllama.so.0 mode = %v, want a symlink", info.Mode())
			}
			target, err := os.Readlink(link)
			if err != nil {
				t.Fatal(err)
			}
			if target != "libllama.so.0.3.0" {
				t.Fatalf("symlink target = %q, want libllama.so.0.3.0", target)
			}
		})
	}
}

func TestDiscoverOllamaBin_keepsCorrectVendorSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use SONAME symlinks")
	}
	root := t.TempDir()
	bin := DefaultOllamaBinPath(root)
	if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("stub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ollamaInstallMarker(ollamaInstallRoot(root)), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	libDir := bundledOllamaLibDir(bin)
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "libllama.so.0.3.0"), []byte("lib"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(libDir, "libllama.so.0")
	if err := os.Symlink("libllama.so.0.3.0", link); err != nil {
		t.Fatal(err)
	}

	if got := DiscoverOllamaBin(root); got != bin {
		t.Fatalf("DiscoverOllamaBin() = %q, want %q", got, bin)
	}
	target, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	if target != "libllama.so.0.3.0" {
		t.Fatalf("symlink target = %q, want unchanged libllama.so.0.3.0", target)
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
