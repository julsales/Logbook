//go:build windows

package ai

import (
	"os"
	"path/filepath"
)

func ollamaBinaryName() string {
	return "ollama.exe"
}

func extraOllamaBinCandidates() []string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return nil
	}
	return []string{filepath.Join(local, "Programs", "Ollama", "ollama.exe")}
}
