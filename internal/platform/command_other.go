//go:build !windows

package platform

import "os/exec"

func configureBackgroundCommand(cmd *exec.Cmd) *exec.Cmd {
	return cmd
}
