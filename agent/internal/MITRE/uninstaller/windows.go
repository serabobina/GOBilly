//go:build windows

package uninstaller

import (
	"Billy/agent/internal/pathutil"
	"Billy/domain/constants"
	"fmt"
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
		constants.RunValueName_Windows,
		"CrashReporter",
		"CrashReporterUpdate",
		"load",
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

	// COM hijacking keys written by setupCOMHijacking.
	comCLSIDs := []string{
		"{01575CFE-9A55-4003-A5E1-F38D1EBDCBE1}",
		"{373984C9-B845-449B-91E7-45AC83036ADE}",
	}
	for _, clsid := range comCLSIDs {
		_ = registry.DeleteKey(registry.CURRENT_USER, fmt.Sprintf(`Software\Classes\CLSID\%s\InProcServer32`, clsid))
		_ = registry.DeleteKey(registry.CURRENT_USER, fmt.Sprintf(`Software\Classes\CLSID\%s`, clsid))
	}

	// Shell extension written by setupShellExtension.
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\*\shell\OpenWithCrashReporter\command`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\*\shell\OpenWithCrashReporter`)

	os.Remove(constants.StartupLnkPath_Windows)
	os.Remove(filepath.Join(constants.StartupDir_Windows, "WindowsSecurity.lnk"))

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
	// SelfDelete renames the exe to .tmp inside this dir, so a plain
	// os.Remove on the dir fails on non-empty; purge the leftovers first.
	os.Remove(constants.HiddenPath_Windows + ".tmp")
	os.Remove(constants.HiddenPath_Windows + ".old")
	pathutil.RemoveWithRetry(constants.PersistenceDir_Windows)

	return nil
}
