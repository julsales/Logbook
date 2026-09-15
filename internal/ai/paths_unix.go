//go:build !windows

package ai

import "path/filepath"

func ollamaBinaryName() string {
	return "ollama"
}

// bundledOllamaRelParts is the official Linux tarball layout: bin/ollama with
// vendor ggml libraries at ../lib/ollama.
func bundledOllamaRelParts() []string {
	return []string{"bin", "ollama"}
}

func bundledOllamaLibDir(binPath string) string {
	return filepath.Clean(filepath.Join(filepath.Dir(binPath), "..", "lib", "ollama"))
}
