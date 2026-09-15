package ai

import (
	"os"
	"path/filepath"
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

func regularDirNotSymlink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func regularFileExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}
