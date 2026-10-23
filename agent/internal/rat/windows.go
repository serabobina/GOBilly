//go:build windows

package rat

import (
	"Billy/agent/internal/pathutil"
	"os"
	"os/exec"
	"time"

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

	go func() {
		time.Sleep(3 * time.Second)
		pathutil.RemoveWithRetry(originalPath)
	}()

	return nil
}
