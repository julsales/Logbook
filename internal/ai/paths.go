package ai

import "path/filepath"

// DefaultOllamaBinPath returns the expected bundled Ollama executable path under app data.
func DefaultOllamaBinPath(appDataRoot string) string {
	return filepath.Join(appDataRoot, "ollama", ollamaBinaryName())
}

// DefaultModelsDir returns the app-managed models directory under app data.
func DefaultModelsDir(appDataRoot string) string {
	return filepath.Join(appDataRoot, "models")
}
