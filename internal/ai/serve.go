package ai

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func defaultServe(_ context.Context, r *Runtime) (ProcessHandle, error) {
	if r.cfg.BinPath == "" {
		return nil, fmt.Errorf("ollama binary path is required")
	}

	host := r.cfg.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		return nil, err
	}

	_, port, err := netSplitHostPort(host)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(r.cfg.BinPath, "serve")
	cmd.Env = append(withoutOllamaEnv(os.Environ()),
		"OLLAMA_HOST=127.0.0.1:"+port,
		"OLLAMA_MODELS="+r.cfg.ModelsDir,
	)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ollama serve: %w", err)
	}

	r.logger.Info("ollama runtime spawned", "pid", cmd.Process.Pid, "host", host)
	return &execProcessHandle{cmd: cmd}, nil
}

func withoutOllamaEnv(env []string) []string {
	filtered := make([]string, 0, len(env))
	for _, entry := range env {
		if strings.HasPrefix(entry, "OLLAMA_HOST=") || strings.HasPrefix(entry, "OLLAMA_MODELS=") {
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
}
