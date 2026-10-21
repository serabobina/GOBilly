//go:build windows

package pathutil

import (
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
)

const moveFileDelayUntilReboot = 0x4

func RemoveWithRetry(path string) {
	for i := 0; i < 15; i++ {
		if err := os.Remove(path); err == nil {
			return
		}
		if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}

	if ptr, err := windows.UTF16PtrFromString(path); err == nil {
		_ = windows.MoveFileEx(ptr, nil, moveFileDelayUntilReboot)
	}
}

func SelfDelete() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	exePath, err := filepath.Abs(exe)
	if err != nil {
		return
	}

	tmpPath := exePath + ".tmp"

	renamed := false
	for i := 0; i < 10; i++ {
		if err := os.Rename(exePath, tmpPath); err == nil {
			renamed = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}

	target := exePath
	if renamed {
		target = tmpPath
	}
	if ptr, err := windows.UTF16PtrFromString(target); err == nil {
		_ = windows.MoveFileEx(ptr, nil, moveFileDelayUntilReboot)
	}
}
