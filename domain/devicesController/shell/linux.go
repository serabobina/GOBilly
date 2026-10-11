//go:build linux

package shell

import (
	"context"
	"os/exec"
	"syscall"
)

type linuxShell struct{}

func newShellController() ShellController {
	return &linuxShell{}
}

func (s *linuxShell) Execute(ctx context.Context, command string, out bool, newProcess bool) (string, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	if newProcess {
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Setpgid: true,
			Pgid:    0,
		}
	}

	if out {
		out, err := cmd.CombinedOutput()

		return string(out), err
	}

	return "", cmd.Start()
}
