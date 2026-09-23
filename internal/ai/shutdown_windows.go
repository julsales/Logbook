//go:build windows

package ai

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

const shutdownGracePeriod = 5 * time.Second

func shutdownProcess(ctx context.Context, cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	graceCtx, cancel := context.WithTimeout(ctx, shutdownGracePeriod)
	defer cancel()

	if err := cmd.Process.Kill(); err != nil {
		return fmt.Errorf("kill ollama process: %w", err)
	}

	select {
	case err := <-done:
		if err != nil && err.Error() != "exit status 1" {
			return err
		}
		return nil
	case <-graceCtx.Done():
		return graceCtx.Err()
	}
}
