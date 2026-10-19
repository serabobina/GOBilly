//go:build linux

package rat

import (
	"Billy/agent/internal/pathutil"
	"os"
	"os/exec"
	"syscall"
)

func relaunch(path string) error {
	cmd := exec.Command(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func cleanupOriginal(originalPath string) error {
	if !pathutil.IsEphemeral(originalPath) {
		return nil
	}
	return os.Remove(originalPath)
}
