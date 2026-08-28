package ai

import (
	"context"
	"os/exec"
)

// ProcessHandle is a spawned Ollama child process or test double.
type ProcessHandle interface {
	Shutdown(ctx context.Context) error
}

type execProcessHandle struct {
	cmd *exec.Cmd
}

func (p *execProcessHandle) Shutdown(ctx context.Context) error {
	return shutdownProcess(ctx, p.cmd)
}

type noopProcessHandle struct{}

func (p *noopProcessHandle) Shutdown(context.Context) error {
	return nil
}
