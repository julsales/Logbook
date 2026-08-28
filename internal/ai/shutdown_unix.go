//go:build !windows

package ai

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

const shutdownGracePeriod = 5 * time.Second

func shutdownProcess(ctx context.Context, cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		return cmd.Process.Kill()
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	graceCtx, cancel := context.WithTimeout(ctx, shutdownGracePeriod)
	defer cancel()

	select {
	case err := <-done:
		return normalizeShutdownErr(err)
	case <-graceCtx.Done():
		if killErr := cmd.Process.Kill(); killErr != nil {
			return fmt.Errorf("kill ollama process: %w", killErr)
		}
		<-done
		return graceCtx.Err()
	}
}

func normalizeShutdownErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if msg == "signal: killed" || msg == "signal: terminated" {
		return nil
	}
	return err
}
