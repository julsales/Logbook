//go:build windows

package ai

import "path/filepath"

func ollamaBinaryName() string {
	return "ollama.exe"
}

// bundledOllamaRelParts matches Windows Ollama, which loads lib/ollama next to the exe.
func bundledOllamaRelParts() []string {
	return []string{"ollama.exe"}
}

func bundledOllamaLibDir(binPath string) string {
	return filepath.Join(filepath.Dir(binPath), "lib", "ollama")
}
