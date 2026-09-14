package ai

import (
	"os"
	"path/filepath"
)

// DefaultOllamaBinPath returns the expected bundled Ollama executable path under app data.
func DefaultOllamaBinPath(appDataRoot string) string {
	return filepath.Join(appDataRoot, "ollama", ollamaBinaryName())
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

func bundledOllamaReady(appDataRoot string) bool {
	dest := DefaultOllamaBinPath(appDataRoot)
	ollamaDir := filepath.Dir(dest)
	return regularFileExists(dest) && regularFileExists(ollamaInstallMarker(ollamaDir)) && regularDirNotSymlink(ollamaDir)
}

func ollamaInstallMarker(ollamaDir string) string {
	return filepath.Join(ollamaDir, ".install-complete")
}

func regularDirNotSymlink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func regularFileExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}
