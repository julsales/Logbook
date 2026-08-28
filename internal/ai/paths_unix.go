//go:build !windows

package ai

func ollamaBinaryName() string {
	return "ollama"
}

func extraOllamaBinCandidates() []string {
	return []string{
		"/usr/local/bin/ollama",
		"/opt/homebrew/bin/ollama",
		"/usr/bin/ollama",
	}
}
