//go:build windows

package shell

import (
	"context"
	"os/exec"

	"golang.org/x/sys/windows"
)

type windowsShell struct{}

func newShellController() ShellController {
	return &windowsShell{}
}

func (s *windowsShell) Execute(ctx context.Context, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "cmd", "/C", command)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	out, err := cmd.CombinedOutput()

	return string(out), err
}
