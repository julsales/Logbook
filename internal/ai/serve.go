package ai

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"logbook/internal/platform"
)

func defaultServe(_ context.Context, r *Runtime) (ProcessHandle, error) {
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

	resolvedBin, resolvedModels, err := prepareServePaths(r.cfg.BinPath, r.cfg.ModelsDir)
	if err != nil {
		r.logger.Warn("ollama binary rejected", "reason", rejectionReason(err))
		return nil, err
	}

	cmd := platform.BackgroundCommand(resolvedBin, "serve")
	cmd.Env = withOllamaLibraryPath(append(withoutOllamaEnv(os.Environ()),
		"OLLAMA_HOST=127.0.0.1:"+port,
		"OLLAMA_MODELS="+resolvedModels,
	), resolvedBin)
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

func withOllamaLibraryPath(env []string, binPath string) []string {
	if runtime.GOOS != "linux" {
		return env
	}
	libDir := bundledOllamaLibDir(binPath)
	if !regularDirNotSymlink(libDir) {
		return env
	}

	const prefix = "LD_LIBRARY_PATH="
	existing := ""
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			existing = strings.TrimPrefix(entry, prefix)
			continue
		}
		out = append(out, entry)
	}
	if existing != "" {
		out = append(out, prefix+libDir+string(os.PathListSeparator)+existing)
		return out
	}
	return append(out, prefix+libDir)
}
