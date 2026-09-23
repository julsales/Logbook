package ai

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// DefaultOllamaBinPath returns the expected bundled Ollama executable path under app data.
func DefaultOllamaBinPath(appDataRoot string) string {
	parts := append([]string{ollamaInstallRoot(appDataRoot)}, bundledOllamaRelParts()...)
	return filepath.Join(parts...)
}

// DefaultModelsDir returns the app-managed models directory under app data.
func DefaultModelsDir(appDataRoot string) string {
	return filepath.Join(appDataRoot, "models")
}

// DiscoverOllamaBin returns the bundled binary under app data, or empty if it is
// missing. PATH and well-known install locations are ignored: serve and pull
// reject binaries outside app-data, so discovering them would only enable a
// fallback exec of an unpinned system copy.
func DiscoverOllamaBin(appDataRoot string) string {
	if appDataRoot == "" {
		return ""
	}
	if !bundledOllamaReady(appDataRoot) {
		return ""
	}
	return DefaultOllamaBinPath(appDataRoot)
}

func ollamaInstallRoot(appDataRoot string) string {
	return filepath.Join(appDataRoot, "ollama")
}

func bundledOllamaReady(appDataRoot string) bool {
	migrateFlattenedLinuxBinary(appDataRoot)
	repairOllamaLibExecutables(appDataRoot)
	repairOllamaLibSymlinks(appDataRoot)
	dest := DefaultOllamaBinPath(appDataRoot)
	ollamaDir := ollamaInstallRoot(appDataRoot)
	return regularFileExists(dest) && regularFileExists(ollamaInstallMarker(ollamaDir)) && regularDirNotSymlink(ollamaDir)
}

func ollamaInstallMarker(ollamaDir string) string {
	return filepath.Join(ollamaDir, ".install-complete")
}

// migrateFlattenedLinuxBinary moves a previous Linux install that placed the
// executable next to lib/ollama. Official Ollama looks up ggml at
// dirname(exe)/../lib/ollama, so that flattened layout can pull models and
// then 500 on chat/summary.
func migrateFlattenedLinuxBinary(appDataRoot string) {
	dest := DefaultOllamaBinPath(appDataRoot)
	root := ollamaInstallRoot(appDataRoot)
	oldBin := filepath.Join(root, ollamaBinaryName())
	if oldBin == dest || !regularDirNotSymlink(root) || !regularFileExists(oldBin) {
		return
	}
	if regularFileExists(dest) {
		_ = os.Remove(oldBin)
		return
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return
	}
	if err := os.Rename(oldBin, dest); err != nil {
		return
	}
	oldPin := pinPathForBinary(oldBin)
	newPin := pinPathForBinary(dest)
	if regularFileExists(oldPin) && !regularFileExists(newPin) {
		_ = os.Rename(oldPin, newPin)
	}
}

// repairOllamaLibExecutables restores the executable bit on the vendor helper
// binaries (llama-server, llama-quantize) for installs extracted before the
// installer preserved archive modes. Ollama pulls fine without it but fails
// chat and summaries with HTTP 500 "permission denied" when it cannot exec
// llama-server. Only owner-only permissions are applied; shared libraries and
// license text are left untouched.
func repairOllamaLibExecutables(appDataRoot string) {
	if runtime.GOOS == "windows" {
		return
	}
	root := ollamaInstallRoot(appDataRoot)
	if !regularDirNotSymlink(root) {
		return
	}
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		if strings.Contains(entry.Name(), ".so") {
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil || info.Mode().Perm()&0o111 != 0 {
			return nil
		}
		if !hasELFMagic(path) {
			return nil
		}
		_ = os.Chmod(path, 0o700)
		return nil
	})
}

func hasELFMagic(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return false
	}
	return magic == [4]byte{0x7f, 'E', 'L', 'F'}
}

// repairOllamaLibSymlinks recreates the SONAME symlinks (libllama.so.0 ->
// libllama.so.0.3.0) for installs extracted before the installer preserved
// archive symlinks. Dangling links, wrong targets, and regular files sitting
// on the SONAME path are replaced. Without a correct relative link the
// dynamic loader cannot resolve the vendor libraries and llama-server exits
// with status 127.
func repairOllamaLibSymlinks(appDataRoot string) {
	if runtime.GOOS == "windows" {
		return
	}
	libDir := bundledOllamaLibDir(DefaultOllamaBinPath(appDataRoot))
	if !regularDirNotSymlink(libDir) {
		return
	}
	_ = filepath.WalkDir(libDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		linkName, ok := versionedLibLinkName(entry.Name())
		if !ok {
			return nil
		}
		linkPath := filepath.Join(filepath.Dir(path), linkName)
		if hasExpectedVendorLibLink(linkPath, entry.Name()) {
			return nil
		}
		_ = os.Remove(linkPath)
		_ = os.Symlink(entry.Name(), linkPath)
		return nil
	})
}

func hasExpectedVendorLibLink(linkPath, target string) bool {
	got, err := os.Readlink(linkPath)
	return err == nil && got == target
}

// versionedLibLinkName returns the SONAME-style link (name.so.MAJOR) implied by
// a versioned shared-library filename such as libllama.so.0.3.0, or false when
// the name carries no numeric major version.
func versionedLibLinkName(name string) (string, bool) {
	idx := strings.Index(name, ".so.")
	if idx < 0 {
		return "", false
	}
	prefix := name[:idx+len(".so.")]
	major, _, _ := strings.Cut(name[len(prefix):], ".")
	if major == "" {
		return "", false
	}
	if _, err := strconv.Atoi(major); err != nil {
		return "", false
	}
	return prefix + major, true
}

func regularDirNotSymlink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func regularFileExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}
