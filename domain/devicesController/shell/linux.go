//go:build linux

package shell

import (
	"context"
	"os/exec"
)

type linuxShell struct{}

func newShellController() ShellController {
	return &linuxShell{}
}

func (s *linuxShell) Execute(ctx context.Context, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)

	out, err := cmd.CombinedOutput()

	return string(out), err
}
