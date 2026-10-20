//go:build windows

package platform

import (
	"context"
	"os/exec"
	"testing"

	"golang.org/x/sys/windows"
)

func TestBackgroundCommandsDoNotCreateConsoleWindows(t *testing.T) {
	tests := map[string]func() *exec.Cmd{
		"without context": func() *exec.Cmd { return BackgroundCommand("ollama.exe", "serve") },
		"with context": func() *exec.Cmd {
			return BackgroundCommandContext(context.Background(), "ollama.exe", "pull", "model")
		},
	}

	for name, build := range tests {
		t.Run(name, func(t *testing.T) {
			cmd := build()
			if cmd.SysProcAttr == nil {
				t.Fatal("background command is missing Windows process attributes")
			}
			if !cmd.SysProcAttr.HideWindow {
				t.Fatal("background command must hide its window")
			}
			if cmd.SysProcAttr.CreationFlags&windows.CREATE_NO_WINDOW == 0 {
				t.Fatal("background command must use CREATE_NO_WINDOW")
			}
		})
	}
}
