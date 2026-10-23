package platform

import (
	"context"
	"os/exec"
)

// BackgroundCommand creates a child process without a console window on Windows.
func BackgroundCommand(name string, args ...string) *exec.Cmd {
	return configureBackgroundCommand(exec.Command(name, args...))
}

// BackgroundCommandContext is BackgroundCommand with context cancellation.
func BackgroundCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	return configureBackgroundCommand(exec.CommandContext(ctx, name, args...))
}
