//go:build windows

package uninstaller

import (
	"Billy/agent/internal/pathutil"
	"Billy/domain/constants"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type windowsUninstaller struct{}

func newUninstaller() Uninstaller {
	return &windowsUninstaller{}
}

func (u *windowsUninstaller) Uninstall() error {
	runKeys := []string{
		`Software\Microsoft\Windows\CurrentVersion\Run`,
		`Software\Microsoft\Windows\CurrentVersion\RunOnce`,
		`Software\Microsoft\Windows NT\CurrentVersion\Windows`,
	}
	valueNames := []string{
		constants.RunValueName_Windows, // "CrashReporter Update"
		"CrashReporter",
		"CrashReporterUpdate",
		"load",
		// artifacts of the pre-merge profile (compat cleanup)
		"Windows Security Health",
		"WindowsUpdate",
	}
	for _, keyPath := range runKeys {
		if key, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE); err == nil {
			for _, valueName := range valueNames {
				_ = key.DeleteValue(valueName)
			}
			key.Close()
		}
	}

	os.Remove(constants.StartupLnkPath_Windows)
	// pre-merge profile lnk (compat cleanup)
	os.Remove(filepath.Join(constants.StartupDir_Windows, "WindowsSecurity.lnk"))

	// scheduled task existed only in the pre-merge profile (compat cleanup)
	task := exec.Command("schtasks", "/delete", "/tn", "WindowsSecurityHealth", "/f")
	task.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	_ = task.Run()

	backupPath := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Protect", constants.PersistenceName_Windows)
	os.Remove(backupPath)

	if self, err := os.Executable(); err == nil && pathutil.SamePath(self, constants.HiddenPath_Windows) {
		pathutil.SelfDelete()
	} else {
		pathutil.RemoveWithRetry(constants.HiddenPath_Windows)
	}
	pathutil.RemoveWithRetry(constants.PersistenceDir_Windows)

	return nil
}
