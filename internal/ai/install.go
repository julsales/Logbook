package ai

import (
	"archive/tar"
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/klauspost/compress/zstd"

	"logbook/internal/platform"
)

const bundledOllamaVersion = "v0.34.0"

const (
	installStatusDownload = "Downloading local AI engine…"
	installStatusExtract  = "Installing local AI engine…"
	maxArchiveBytes       = 4 << 30
	maxExtractedBytes     = 8 << 30
	maxFileBytes          = 2 << 30
)

// InstallProgress is one official-engine download/extract event. It never
// includes note bodies, prompts, or model responses.
type InstallProgress struct {
	Status    string
	Completed int64
	Total     int64
}

// InstallOptions overrides the pinned GitHub asset in tests. Production
// callers leave URL and SHA empty so the baked-in release is used.
type InstallOptions struct {
	URL        string
	SHA256     string
	HTTPClient *http.Client
	IncludeGPU bool
}

type ollamaAsset struct {
	Name   string
	URL    string
	SHA256 string
	Format string
}

// EnsureBinaryFunc installs the official Ollama binary under app-data.
type EnsureBinaryFunc func(ctx context.Context, appData string, onProgress func(InstallProgress)) (string, error)

func pinnedOllamaAsset() (ollamaAsset, error) {
	switch {
	case runtime.GOOS == "linux" && runtime.GOARCH == "amd64":
		return ollamaAsset{
			Name:   "ollama-linux-amd64.tar.zst",
			URL:    "https://github.com/ollama/ollama/releases/download/" + bundledOllamaVersion + "/ollama-linux-amd64.tar.zst",
			SHA256: "cf95886728959aa09910bb34de5cca1cc5a8f68003b5597197d3f2c2d57c0804",
			Format: "tar.zst",
		}, nil
	case runtime.GOOS == "linux" && runtime.GOARCH == "arm64":
		return ollamaAsset{
			Name:   "ollama-linux-arm64.tar.zst",
			URL:    "https://github.com/ollama/ollama/releases/download/" + bundledOllamaVersion + "/ollama-linux-arm64.tar.zst",
			SHA256: "6a9e5b3650c2024d8a78da86b23876f6eea238657a3262d7e5ec0f3688c5d28e",
			Format: "tar.zst",
		}, nil
	case runtime.GOOS == "windows" && runtime.GOARCH == "amd64":
		return ollamaAsset{
			Name:   "ollama-windows-amd64.zip",
			URL:    "https://github.com/ollama/ollama/releases/download/" + bundledOllamaVersion + "/ollama-windows-amd64.zip",
			SHA256: "a7dd1b174f39d3d1b8a25d4cbc86045d0e190b17187bfdcbe2f2ee3b5a11470e",
			Format: "zip",
		}, nil
	default:
		return ollamaAsset{}, fmt.Errorf("%w: no official ollama build for %s/%s", ErrInstallUnsupported, runtime.GOOS, runtime.GOARCH)
	}
}

// EnsureOllamaBinary returns the app-data Ollama executable, downloading the
// pinned official release when it is missing. PATH copies are never used.
func EnsureOllamaBinary(ctx context.Context, appData string, opts InstallOptions, onProgress func(InstallProgress)) (string, error) {
	if strings.TrimSpace(appData) == "" {
		return "", fmt.Errorf("%w: app-data unavailable", ErrBinaryRejected)
	}
	absApp, err := filepath.Abs(filepath.Clean(appData))
	if err != nil {
		return "", fmt.Errorf("%w: app-data unavailable", ErrBinaryRejected)
	}

	if bundledOllamaReady(absApp) {
		return DefaultOllamaBinPath(absApp), nil
	}

	asset, err := pinnedOllamaAsset()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(opts.URL) != "" {
		asset.URL = strings.TrimSpace(opts.URL)
	}
	if strings.TrimSpace(opts.SHA256) != "" {
		asset.SHA256 = strings.ToLower(strings.TrimSpace(opts.SHA256))
	}
	if opts.HTTPClient == nil && !strings.HasPrefix(asset.URL, "https://") {
		return "", fmt.Errorf("%w: download must use https", ErrInstallFailed)
	}

	ollamaDir, err := prepareManagedOllamaDir(absApp)
	if err != nil {
		return "", err
	}

	stage, err := os.MkdirTemp(absApp, ".ollama-stage-*")
	if err != nil {
		return "", fmt.Errorf("%w: stage dir: %w", ErrInstallFailed, err)
	}
	defer func() { _ = os.RemoveAll(stage) }()
	_ = platform.RestrictToCurrentUser(stage)

	archivePath := filepath.Join(stage, asset.Name)
	emit(onProgress, InstallProgress{Status: installStatusDownload})
	if err := downloadPinnedFile(ctx, opts.HTTPClient, asset.URL, asset.SHA256, archivePath, onProgress); err != nil {
		return "", err
	}

	emit(onProgress, InstallProgress{Status: installStatusExtract})
	if err := extractOllamaArchive(ctx, archivePath, stage, asset.Format, opts.IncludeGPU); err != nil {
		return "", err
	}
	if err := canceledInstall(ctx); err != nil {
		return "", err
	}

	stagedBin := filepath.Join(append([]string{stage}, bundledOllamaRelParts()...)...)
	if !regularFileExists(stagedBin) {
		return "", fmt.Errorf("%w: archive did not contain %s", ErrInstallFailed, filepath.Join(bundledOllamaRelParts()...))
	}

	dest, err := commitStagedOllama(ctx, stage, ollamaDir)
	if err != nil {
		return "", err
	}
	if !bundledOllamaReady(absApp) {
		return "", fmt.Errorf("%w: not a regular file", ErrBinaryRejected)
	}
	return dest, nil
}

func prepareManagedOllamaDir(appData string) (string, error) {
	ollamaDir := ollamaInstallRoot(appData)
	absDir, err := filepath.Abs(filepath.Clean(ollamaDir))
	if err != nil || !pathWithinRoot(appData, absDir) {
		return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
	}

	info, err := os.Lstat(absDir)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("%w: symlink", ErrBinaryRejected)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("%w: not a directory", ErrBinaryRejected)
		}
		resolved, resErr := filepath.EvalSymlinks(absDir)
		if resErr != nil {
			return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
		}
		resolved, resErr = filepath.Abs(resolved)
		if resErr != nil || !pathWithinRoot(appData, resolved) {
			return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
		}
	case errors.Is(err, os.ErrNotExist):
		if mkErr := os.Mkdir(absDir, 0o700); mkErr != nil {
			return "", fmt.Errorf("%w: create ollama dir: %w", ErrInstallFailed, mkErr)
		}
	default:
		return "", fmt.Errorf("%w: inspect ollama dir: %w", ErrInstallFailed, err)
	}

	_ = platform.RestrictToCurrentUser(absDir)
	return absDir, nil
}

func commitStagedOllama(ctx context.Context, stage, ollamaDir string) (string, error) {
	if err := canceledInstall(ctx); err != nil {
		return "", err
	}
	dest := filepath.Join(append([]string{ollamaDir}, bundledOllamaRelParts()...)...)
	marker := ollamaInstallMarker(ollamaDir)
	_ = os.Remove(marker)
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return "", fmt.Errorf("%w: install bin dir: %w", ErrInstallFailed, err)
	}
	_ = platform.RestrictToCurrentUser(filepath.Dir(dest))

	stagedLib := filepath.Join(stage, "lib")
	if info, err := os.Lstat(stagedLib); err == nil && info.Mode()&os.ModeSymlink == 0 && info.IsDir() {
		libDest := filepath.Join(ollamaDir, "lib")
		if err := replaceManagedDir(libDest, stagedLib, ollamaDir); err != nil {
			return "", err
		}
		_ = platform.RestrictToCurrentUser(libDest)
	}

	if err := canceledInstall(ctx); err != nil {
		return "", err
	}

	stagedBin := filepath.Join(append([]string{stage}, bundledOllamaRelParts()...)...)
	if err := replaceFile(stagedBin, dest); err != nil {
		_ = os.Remove(dest)
		return "", err
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(dest, 0o700); err != nil {
			_ = os.Remove(dest)
			return "", fmt.Errorf("%w: permissions", ErrBinaryRejected)
		}
	}
	_ = platform.RestrictToCurrentUser(dest)

	if err := canceledInstall(ctx); err != nil {
		_ = os.Remove(dest)
		return "", err
	}

	if err := os.WriteFile(marker, []byte(bundledOllamaVersion+"\n"), 0o600); err != nil {
		_ = os.Remove(dest)
		return "", fmt.Errorf("%w: install marker: %w", ErrInstallFailed, err)
	}
	_ = platform.RestrictToCurrentUser(marker)
	return dest, nil
}

func replaceManagedDir(dest, src, root string) error {
	absDest, err := filepath.Abs(filepath.Clean(dest))
	if err != nil || !pathWithinRoot(root, absDest) {
		return fmt.Errorf("%w: extract path escape", ErrInstallFailed)
	}
	info, err := os.Lstat(absDest)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: symlink", ErrBinaryRejected)
		}
		if !info.IsDir() {
			return fmt.Errorf("%w: not a directory", ErrBinaryRejected)
		}
		if rmErr := os.RemoveAll(absDest); rmErr != nil {
			return fmt.Errorf("%w: install libs: %w", ErrInstallFailed, rmErr)
		}
	case !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("%w: install libs: %w", ErrInstallFailed, err)
	}
	if err := renameOrCopyDir(src, absDest); err != nil {
		return fmt.Errorf("%w: install libs: %w", ErrInstallFailed, err)
	}
	return nil
}

func emit(onProgress func(InstallProgress), p InstallProgress) {
	if onProgress != nil {
		onProgress(p)
	}
}

func canceledInstall(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", ErrInstallFailed, err)
	}
	return nil
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

func downloadPinnedFile(ctx context.Context, client *http.Client, rawURL, wantSHA, dest string, onProgress func(InstallProgress)) error {
	if client == nil {
		client = &http.Client{}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("%w: build download: %w", ErrInstallFailed, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: download local AI engine", ErrInstallFailed)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("%w: download status %d", ErrInstallFailed, resp.StatusCode)
	}

	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("%w: write archive: %w", ErrInstallFailed, err)
	}
	defer out.Close()

	hasher := sha256.New()
	writer := io.MultiWriter(out, hasher)
	total := resp.ContentLength
	var copied int64
	buf := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("%w: %w", ErrInstallFailed, err)
		}
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if copied+int64(n) > maxArchiveBytes {
				return fmt.Errorf("%w: archive too large", ErrInstallFailed)
			}
			if _, err := writer.Write(buf[:n]); err != nil {
				return fmt.Errorf("%w: write archive: %w", ErrInstallFailed, err)
			}
			copied += int64(n)
			if total > 0 {
				emit(onProgress, InstallProgress{Status: installStatusDownload, Completed: copied, Total: total})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return fmt.Errorf("%w: download local AI engine", ErrInstallFailed)
		}
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("%w: write archive: %w", ErrInstallFailed, err)
	}

	got := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(got, wantSHA) {
		_ = os.Remove(dest)
		return fmt.Errorf("%w: checksum mismatch", ErrInstallFailed)
	}
	_ = platform.RestrictToCurrentUser(dest)
	return nil
}

func extractOllamaArchive(ctx context.Context, archivePath, destDir, format string, includeGPU bool) error {
	if err := canceledInstall(ctx); err != nil {
		return err
	}
	switch format {
	case "tar.zst":
		return extractTarZst(ctx, archivePath, destDir, includeGPU)
	case "zip":
		return extractZip(ctx, archivePath, destDir, includeGPU)
	default:
		return fmt.Errorf("%w: unknown archive format", ErrInstallFailed)
	}
}

func extractTarZst(ctx context.Context, archivePath, destDir string, includeGPU bool) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("%w: open archive: %w", ErrInstallFailed, err)
	}
	defer f.Close()

	dec, err := zstd.NewReader(f)
	if err != nil {
		return fmt.Errorf("%w: zstd: %w", ErrInstallFailed, err)
	}
	defer dec.Close()

	var extracted int64
	tr := tar.NewReader(dec)
	for {
		if err := canceledInstall(ctx); err != nil {
			return err
		}
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: tar: %w", ErrInstallFailed, err)
		}
		rel, ok := mappedArchivePath(hdr.Name, includeGPU)
		if !ok {
			continue
		}
		switch hdr.Typeflag {
		case tar.TypeSymlink:
			if err := writeExtractedSymlink(destDir, rel, hdr.Linkname); err != nil {
				return err
			}
			continue
		case tar.TypeReg, tar.TypeRegA:
		default:
			continue
		}
		if hdr.Size > maxFileBytes {
			return fmt.Errorf("%w: file too large", ErrInstallFailed)
		}
		extracted += hdr.Size
		if extracted > maxExtractedBytes {
			return fmt.Errorf("%w: extracted archive too large", ErrInstallFailed)
		}
		if err := writeExtractedFile(ctx, destDir, rel, hdr.FileInfo().Mode(), io.LimitReader(tr, hdr.Size+1), hdr.Size); err != nil {
			return err
		}
	}
}

func extractZip(ctx context.Context, archivePath, destDir string, includeGPU bool) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("%w: zip: %w", ErrInstallFailed, err)
	}
	defer r.Close()

	var extracted int64
	for _, file := range r.File {
		if err := canceledInstall(ctx); err != nil {
			return err
		}
		rel, ok := mappedArchivePath(file.Name, includeGPU)
		if !ok {
			continue
		}
		if file.FileInfo().IsDir() {
			continue
		}
		if file.UncompressedSize64 > maxFileBytes {
			return fmt.Errorf("%w: file too large", ErrInstallFailed)
		}
		extracted += int64(file.UncompressedSize64)
		if extracted > maxExtractedBytes {
			return fmt.Errorf("%w: extracted archive too large", ErrInstallFailed)
		}
		rc, err := file.Open()
		if err != nil {
			return fmt.Errorf("%w: zip entry: %w", ErrInstallFailed, err)
		}
		writeErr := writeExtractedFile(ctx, destDir, rel, file.Mode(), io.LimitReader(rc, int64(file.UncompressedSize64)+1), int64(file.UncompressedSize64))
		_ = rc.Close()
		if writeErr != nil {
			return writeErr
		}
	}
	return nil
}

func mappedArchivePath(raw string, includeGPU bool) (string, bool) {
	name, err := sanitizeArchiveName(raw)
	if err != nil {
		return "", false
	}
	switch name {
	case "bin/ollama", "ollama":
		if ollamaBinaryName() == "ollama" {
			return filepath.ToSlash(filepath.Join(bundledOllamaRelParts()...)), true
		}
	case "bin/ollama.exe", "ollama.exe":
		if ollamaBinaryName() == "ollama.exe" {
			return filepath.ToSlash(filepath.Join(bundledOllamaRelParts()...)), true
		}
	}
	if strings.HasPrefix(name, "lib/ollama/") || name == "lib/ollama" {
		if skipVendorLib(name, includeGPU) {
			return "", false
		}
		return name, true
	}
	return "", false
}

func sanitizeArchiveName(raw string) (string, error) {
	name := strings.ReplaceAll(raw, "\\", "/")
	name = strings.TrimPrefix(name, "./")
	name = strings.TrimPrefix(name, "/")
	if name == "" || strings.Contains(name, "..") {
		return "", fmt.Errorf("rejected archive path")
	}
	if filepath.IsAbs(name) {
		return "", fmt.Errorf("rejected archive path")
	}
	return name, nil
}

func skipVendorLib(name string, includeCUDA bool) bool {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "/rocm") || strings.Contains(lower, "/mlx") {
		return true
	}
	if !includeCUDA && strings.Contains(lower, "/cuda") {
		return true
	}
	return false
}

func writeExtractedFile(ctx context.Context, destDir, rel string, mode os.FileMode, r io.Reader, size int64) error {
	target := filepath.Join(destDir, filepath.FromSlash(rel))
	cleanDest, err := filepath.Abs(filepath.Clean(destDir))
	if err != nil {
		return fmt.Errorf("%w: extract path", ErrInstallFailed)
	}
	absTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil || !pathWithinRoot(cleanDest, absTarget) {
		return fmt.Errorf("%w: extract path escape", ErrInstallFailed)
	}
	if err := os.MkdirAll(filepath.Dir(absTarget), 0o700); err != nil {
		return fmt.Errorf("%w: extract mkdir: %w", ErrInstallFailed, err)
	}
	perm := ownerOnlyMode(mode)
	out, err := os.OpenFile(absTarget, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("%w: extract write: %w", ErrInstallFailed, err)
	}
	defer out.Close()
	written, err := io.Copy(out, ctxReader{ctx: ctx, r: r})
	if err != nil {
		if ctx.Err() != nil {
			return canceledInstall(ctx)
		}
		return fmt.Errorf("%w: extract write: %w", ErrInstallFailed, err)
	}
	if size >= 0 && written > size {
		return fmt.Errorf("%w: extract size mismatch", ErrInstallFailed)
	}
	_ = platform.RestrictToCurrentUser(absTarget)
	// RestrictToCurrentUser forces 0600, so re-apply the owner-only mode to keep
	// the executable bit on vendor helper binaries.
	if err := os.Chmod(absTarget, perm); err != nil {
		return fmt.Errorf("%w: extract permissions", ErrInstallFailed)
	}
	return nil
}

// ownerOnlyMode keeps engine artifacts readable only by the current user while
// preserving the executable bit the official archive sets on helper binaries
// such as llama-server. Without that bit Ollama pulls models but then fails
// chat and summaries with HTTP 500 "permission denied".
func ownerOnlyMode(mode os.FileMode) os.FileMode {
	if mode&0o111 != 0 {
		return 0o700
	}
	return 0o600
}

// writeExtractedSymlink recreates an archive symlink inside destDir, rejecting
// absolute targets and any target that would resolve outside destDir. Dropping
// these links leaves the SONAME entries (libllama.so.0, libggml.so.0, …)
// missing, so Ollama pulls models but llama-server fails to start with a
// dynamic-loader "not found" error.
func writeExtractedSymlink(destDir, rel, linkTarget string) error {
	target := filepath.Join(destDir, filepath.FromSlash(rel))
	cleanDest, err := filepath.Abs(filepath.Clean(destDir))
	if err != nil {
		return fmt.Errorf("%w: extract path", ErrInstallFailed)
	}
	absTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil || !pathWithinRoot(cleanDest, absTarget) {
		return fmt.Errorf("%w: extract path escape", ErrInstallFailed)
	}
	if linkTarget == "" || filepath.IsAbs(linkTarget) {
		return fmt.Errorf("%w: symlink target rejected", ErrInstallFailed)
	}
	resolved := filepath.Clean(filepath.Join(filepath.Dir(absTarget), filepath.FromSlash(linkTarget)))
	if !pathWithinRoot(cleanDest, resolved) {
		return fmt.Errorf("%w: symlink target escape", ErrInstallFailed)
	}
	if err := os.MkdirAll(filepath.Dir(absTarget), 0o700); err != nil {
		return fmt.Errorf("%w: extract mkdir: %w", ErrInstallFailed, err)
	}
	_ = os.Remove(absTarget)
	if err := os.Symlink(linkTarget, absTarget); err != nil {
		return fmt.Errorf("%w: extract symlink: %w", ErrInstallFailed, err)
	}
	return nil
}

func replaceFile(src, dest string) error {
	_ = os.Remove(dest)
	if err := os.Rename(src, dest); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("%w: install binary: %w", ErrInstallFailed, err)
	}
	defer in.Close()
	perm := os.FileMode(0o600)
	if info, statErr := in.Stat(); statErr == nil {
		perm = ownerOnlyMode(info.Mode())
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("%w: install binary: %w", ErrInstallFailed, err)
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("%w: install binary: %w", ErrInstallFailed, err)
	}
	if err := os.Chmod(dest, perm); err != nil {
		return fmt.Errorf("%w: install binary: %w", ErrInstallFailed, err)
	}
	return nil
}

func renameOrCopyDir(src, dest string) error {
	if err := os.Rename(src, dest); err == nil {
		return nil
	}
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(src, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, linkErr := os.Readlink(path)
			if linkErr != nil {
				return linkErr
			}
			return replaceSymlink(target, dest, linkTarget)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return replaceFile(path, target)
	})
}

// replaceSymlink recreates a staged symlink inside dest, rejecting absolute
// targets and any target that would resolve outside dest. Official Ollama
// ships the SONAME links (for example libllama.so.0) as relative symlinks.
func replaceSymlink(linkPath, root, linkTarget string) error {
	if linkTarget == "" || filepath.IsAbs(linkTarget) {
		return fmt.Errorf("%w: install symlink: rejected target", ErrInstallFailed)
	}
	absRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return fmt.Errorf("%w: install symlink: %w", ErrInstallFailed, err)
	}
	absLink, err := filepath.Abs(filepath.Clean(linkPath))
	if err != nil || !pathWithinRoot(absRoot, absLink) {
		return fmt.Errorf("%w: install symlink: escape", ErrInstallFailed)
	}
	resolved := filepath.Clean(filepath.Join(filepath.Dir(absLink), filepath.FromSlash(linkTarget)))
	if !pathWithinRoot(absRoot, resolved) {
		return fmt.Errorf("%w: install symlink: escape", ErrInstallFailed)
	}
	_ = os.Remove(absLink)
	if err := os.Symlink(linkTarget, absLink); err != nil {
		return fmt.Errorf("%w: install symlink: %w", ErrInstallFailed, err)
	}
	return nil
}
