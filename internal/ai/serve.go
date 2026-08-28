package ai

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

func defaultServe(ctx context.Context, r *Runtime) (ProcessHandle, error) {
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

	cmd := exec.CommandContext(ctx, r.cfg.BinPath, "serve")
	cmd.Env = append(os.Environ(),
		"OLLAMA_HOST=127.0.0.1:"+port,
		"OLLAMA_MODELS="+r.cfg.ModelsDir,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ollama serve: %w", err)
	}

	r.logger.Info("ollama runtime spawned", "pid", cmd.Process.Pid, "host", host)
	return &execProcessHandle{cmd: cmd}, nil
}
