package ai

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

func TestEnsureOllamaBinary_installsPinnedArchive(t *testing.T) {
	appData := t.TempDir()
	body, sum := testOllamaArchive(t, map[string][]byte{
		archiveBinName():                   []byte("ollama-stub"),
		"lib/ollama/libggml.so":            []byte("cpu-lib"),
		"lib/ollama/cuda_v12/libcudart.so": []byte("gpu-lib"),
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	var sawDownload bool
	got, err := EnsureOllamaBinary(context.Background(), appData, InstallOptions{
		URL:        srv.URL + "/ollama-archive",
		SHA256:     sum,
		HTTPClient: srv.Client(),
	}, func(p InstallProgress) {
		if p.Status == installStatusDownload && p.Total > 0 {
			sawDownload = true
		}
	})
	if err != nil {
		t.Fatalf("EnsureOllamaBinary() error = %v", err)
	}
	want := DefaultOllamaBinPath(appData)
	if got != want {
		t.Fatalf("EnsureOllamaBinary() = %q, want %q", got, want)
	}
	data, err := os.ReadFile(got)
	if err != nil {
		t.Fatalf("read installed binary: %v", err)
	}
	if string(data) != "ollama-stub" {
		t.Fatalf("installed binary = %q, want stub", data)
	}
	libDir := bundledOllamaLibDir(got)
	if _, err := os.Stat(filepath.Join(libDir, "libggml.so")); err != nil {
		t.Fatalf("cpu lib missing at ollama lookup path %q: %v", libDir, err)
	}
	if _, err := os.Stat(filepath.Join(libDir, "cuda_v12", "libcudart.so")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cuda lib should be skipped on CPU install, err=%v", err)
	}
	if !sawDownload {
		t.Fatal("expected download progress with a known total")
	}
	if !regularFileExists(ollamaInstallMarker(ollamaInstallRoot(appData))) {
		t.Fatal("completed install must write the install marker")
	}
}

func TestEnsureOllamaBinary_skipsDownloadWhenPresent(t *testing.T) {
	appData := t.TempDir()
	dest := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("already"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ollamaInstallMarker(ollamaInstallRoot(appData)), []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := EnsureOllamaBinary(context.Background(), appData, InstallOptions{
		URL: "http://127.0.0.1:1/should-not-hit",
	}, func(InstallProgress) {
		t.Fatal("progress should not run when the binary is already present")
	})
	if err != nil {
		t.Fatalf("EnsureOllamaBinary() error = %v", err)
	}
	if got != dest {
		t.Fatalf("EnsureOllamaBinary() = %q, want %q", got, dest)
	}
}

func TestEnsureOllamaBinary_rejectsChecksumMismatch(t *testing.T) {
	appData := t.TempDir()
	body, _ := testOllamaArchive(t, map[string][]byte{archiveBinName(): []byte("ollama-stub")})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	_, err := EnsureOllamaBinary(context.Background(), appData, InstallOptions{
		URL:        srv.URL,
		SHA256:     strings.Repeat("ab", 32),
		HTTPClient: srv.Client(),
	}, nil)
	if !errors.Is(err, ErrInstallFailed) {
		t.Fatalf("EnsureOllamaBinary() error = %v, want ErrInstallFailed", err)
	}
	if _, err := os.Stat(DefaultOllamaBinPath(appData)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("checksum mismatch must not leave an installed binary")
	}
}

func TestEnsureOllamaBinary_rejectsPathTraversal(t *testing.T) {
	appData := t.TempDir()
	body, sum := testOllamaArchive(t, map[string][]byte{
		archiveBinName(): []byte("ollama-stub"),
		"../../evil":     []byte("nope"),
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	got, err := EnsureOllamaBinary(context.Background(), appData, InstallOptions{
		URL:        srv.URL,
		SHA256:     sum,
		HTTPClient: srv.Client(),
	}, nil)
	if err != nil {
		t.Fatalf("EnsureOllamaBinary() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(appData, "evil")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("traversal entry escaped the stage directory")
	}
	if !regularFileExists(got) {
		t.Fatal("wanted the real binary to still install")
	}
}

func TestEnsureOllamaBinary_keepsCUDAWhenRequested(t *testing.T) {
	appData := t.TempDir()
	body, sum := testOllamaArchive(t, map[string][]byte{
		archiveBinName():                   []byte("ollama-stub"),
		"lib/ollama/cuda_v12/libcudart.so": []byte("gpu-lib"),
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	got, err := EnsureOllamaBinary(context.Background(), appData, InstallOptions{
		URL:        srv.URL,
		SHA256:     sum,
		HTTPClient: srv.Client(),
		IncludeGPU: true,
	}, nil)
	if err != nil {
		t.Fatalf("EnsureOllamaBinary() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(bundledOllamaLibDir(got), "cuda_v12", "libcudart.so")); err != nil {
		t.Fatalf("cuda lib missing: %v", err)
	}
}

func TestEnsureOllamaBinary_repairsIncompleteInstall(t *testing.T) {
	appData := setupIsolatedAppData(t)
	dest := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("partial"), 0o700); err != nil {
		t.Fatal(err)
	}

	body, sum := testOllamaArchive(t, map[string][]byte{
		archiveBinName():        []byte("repaired"),
		"lib/ollama/libggml.so": []byte("cpu-lib"),
	})
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	got, err := EnsureOllamaBinary(context.Background(), appData, InstallOptions{
		URL:        srv.URL,
		SHA256:     sum,
		HTTPClient: srv.Client(),
	}, nil)
	if err != nil {
		t.Fatalf("EnsureOllamaBinary() error = %v", err)
	}
	if hits == 0 {
		t.Fatal("incomplete install must retry the download")
	}
	data, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "repaired" {
		t.Fatalf("installed binary = %q, want repaired", data)
	}
	if _, err := os.Stat(filepath.Join(bundledOllamaLibDir(got), "libggml.so")); err != nil {
		t.Fatalf("cpu lib missing after repair: %v", err)
	}
}

func TestEnsureOllamaBinary_cancelsDuringExtract(t *testing.T) {
	appData := t.TempDir()
	body, sum := testOllamaArchive(t, map[string][]byte{
		archiveBinName():        []byte("ollama-stub"),
		"lib/ollama/libggml.so": []byte("cpu-lib"),
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := EnsureOllamaBinary(ctx, appData, InstallOptions{
		URL:        srv.URL,
		SHA256:     sum,
		HTTPClient: srv.Client(),
	}, func(p InstallProgress) {
		if p.Status == installStatusExtract {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("EnsureOllamaBinary() error = %v, want context.Canceled", err)
	}
	dest := DefaultOllamaBinPath(appData)
	if regularFileExists(ollamaInstallMarker(ollamaInstallRoot(appData))) {
		t.Fatal("canceled extract must not write the install marker")
	}
	if regularFileExists(dest) {
		t.Fatal("canceled extract must not commit the engine binary")
	}
}

func TestEnsureOllamaBinary_preservesExecutableVendorBinaries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux uses the tar.zst engine archive")
	}
	archive, err := tarZstdBytesWithModes(map[string]archiveEntry{
		"lib/ollama/llama-server": {Data: []byte("\x7fELFserver"), Mode: 0o755},
		"lib/ollama/libggml.so":   {Data: []byte("\x7fELFshared"), Mode: 0o644},
	})
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(t.TempDir(), "ollama.tar.zst")
	if err := os.WriteFile(archivePath, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	destDir := t.TempDir()
	if err := extractOllamaArchive(context.Background(), archivePath, destDir, "tar.zst", false); err != nil {
		t.Fatalf("extractOllamaArchive() error = %v", err)
	}

	server := filepath.Join(destDir, "lib", "ollama", "llama-server")
	info, err := os.Stat(server)
	if err != nil {
		t.Fatalf("llama-server missing: %v", err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("llama-server mode = %v, want an executable bit", info.Mode().Perm())
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("llama-server mode = %v, want owner-only", info.Mode().Perm())
	}

	lib, err := os.Stat(filepath.Join(destDir, "lib", "ollama", "libggml.so"))
	if err != nil {
		t.Fatalf("libggml.so missing: %v", err)
	}
	if lib.Mode().Perm()&0o111 != 0 {
		t.Fatalf("libggml.so mode = %v, want no executable bit", lib.Mode().Perm())
	}
}

func TestEnsureOllamaBinary_preservesVendorSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux uses the tar.zst engine archive")
	}
	archive, err := tarZstdBytesWithModes(map[string]archiveEntry{
		"lib/ollama/libllama.so.0.3.0": {Data: []byte("\x7fELFreal"), Mode: 0o644},
		"lib/ollama/libllama.so.0":     {Link: "libllama.so.0.3.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(t.TempDir(), "ollama.tar.zst")
	if err := os.WriteFile(archivePath, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	destDir := t.TempDir()
	if err := extractOllamaArchive(context.Background(), archivePath, destDir, "tar.zst", false); err != nil {
		t.Fatalf("extractOllamaArchive() error = %v", err)
	}

	link := filepath.Join(destDir, "lib", "ollama", "libllama.so.0")
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("symlink missing: %v", err)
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
}

func TestEnsureOllamaBinary_rejectsEscapingSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux uses the tar.zst engine archive")
	}
	archive, err := tarZstdBytesWithModes(map[string]archiveEntry{
		"lib/ollama/evil.so.0": {Link: "../../../../etc/passwd"},
	})
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(t.TempDir(), "ollama.tar.zst")
	if err := os.WriteFile(archivePath, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	destDir := t.TempDir()
	err = extractOllamaArchive(context.Background(), archivePath, destDir, "tar.zst", false)
	if !errors.Is(err, ErrInstallFailed) {
		t.Fatalf("extractOllamaArchive() error = %v, want ErrInstallFailed", err)
	}
	if _, statErr := os.Lstat(filepath.Join(destDir, "lib", "ollama", "evil.so.0")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatal("escaping symlink must not be created")
	}
}

func TestEnsureOllamaBinary_rejectsOllamaDirSymlink(t *testing.T) {
	appData := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(appData, "ollama")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	body, sum := testOllamaArchive(t, map[string][]byte{archiveBinName(): []byte("ollama-stub")})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	_, err := EnsureOllamaBinary(context.Background(), appData, InstallOptions{
		URL:        srv.URL,
		SHA256:     sum,
		HTTPClient: srv.Client(),
	}, nil)
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("EnsureOllamaBinary() error = %v, want ErrBinaryRejected", err)
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("symlink dest received %d entries, want none", len(entries))
	}
}

func archiveBinName() string {
	if runtime.GOOS == "windows" {
		return "bin/ollama.exe"
	}
	return "bin/ollama"
}

func testOllamaArchive(t *testing.T, files map[string][]byte) ([]byte, string) {
	t.Helper()
	var body []byte
	var err error
	if runtime.GOOS == "windows" {
		body, err = zipBytes(files)
	} else {
		body, err = tarZstdBytes(files)
	}
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	return body, hex.EncodeToString(sum[:])
}

type archiveEntry struct {
	Data []byte
	Mode os.FileMode
	// Link writes a symlink entry pointing at Link when set.
	Link string
}

func tarZstdBytes(files map[string][]byte) ([]byte, error) {
	entries := make(map[string]archiveEntry, len(files))
	for name, content := range files {
		entries[name] = archiveEntry{Data: content, Mode: 0o755}
	}
	return tarZstdBytesWithModes(entries)
}

func tarZstdBytesWithModes(files map[string]archiveEntry) ([]byte, error) {
	var tarBuf bytes.Buffer
	tw := tar.NewWriter(&tarBuf)
	for name, entry := range files {
		hdr := &tar.Header{Name: name, Mode: int64(entry.Mode.Perm()), Size: int64(len(entry.Data))}
		if entry.Link != "" {
			hdr.Typeflag = tar.TypeSymlink
			hdr.Linkname = entry.Link
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if entry.Link == "" {
			if _, err := tw.Write(entry.Data); err != nil {
				return nil, err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	enc, err := zstd.NewWriter(&out)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(enc, &tarBuf); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func zipBytes(files map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(content); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
