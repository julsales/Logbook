package ai

import (
	"os"
	"os/exec"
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

// DiscoverOllamaBin prefers the bundled binary, then PATH, then well-known install locations.
func DiscoverOllamaBin(appDataRoot string) string {
	if appDataRoot != "" {
		candidate := DefaultOllamaBinPath(appDataRoot)
		if fileExists(candidate) {
			return candidate
		}
	}
	if looked, err := exec.LookPath("ollama"); err == nil {
		return looked
	}
	for _, candidate := range extraOllamaBinCandidates() {
		if fileExists(candidate) {
			return candidate
		}
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
