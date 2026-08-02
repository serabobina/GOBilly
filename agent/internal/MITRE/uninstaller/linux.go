//go:build linux
// +build linux

package uninstaller

import (
	"Billy/domain/constants"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type linuxUninstaller struct{}

func newUninstaller() Uninstaller {
	return &linuxUninstaller{}
}

func (u *linuxUninstaller) Uninstall() error {
	home := os.Getenv("HOME")

	os.Remove(filepath.Join(home, ".config", "autostart", "gnome-settings-daemon.desktop"))
	os.Remove(filepath.Join(home, ".config", "autostart-scripts", "dbus-session.sh"))

	systemdService := filepath.Join(home, ".config", "systemd", "user", "dbus.service")
	os.Remove(systemdService)
	os.Remove(filepath.Join(home, ".config", "systemd", "user", "default.target.wants", "dbus.service"))
	exec.Command("systemctl", "--user", "daemon-reload").Run()

	if crontabBin, err := exec.LookPath("crontab"); err == nil {
		out, _ := exec.Command(crontabBin, "-l").Output()
		lines := strings.Split(string(out), "\n")
		var cleanLines []string
		for _, line := range lines {
			if !strings.Contains(line, constants.HiddenPath_Linux) && line != "" {
				cleanLines = append(cleanLines, line)
			}
		}
		newCron := strings.Join(cleanLines, "\n") + "\n"
		cmd := exec.Command(crontabBin, "-")
		cmd.Stdin = strings.NewReader(newCron)
		cmd.Run()
	}

	rcFiles := []string{
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".fishrc"),
		filepath.Join(home, ".profile"),
		filepath.Join(home, ".config", "fish", "config.fish"),
	}

	for _, rc := range rcFiles {
		data, err := os.ReadFile(rc)
		if err == nil {
			content := string(data)
			if strings.Contains(content, constants.HiddenPath_Linux) {
				lines := strings.Split(content, "\n")
				var clean []string
				for _, l := range lines {
					if !strings.Contains(l, constants.HiddenPath_Linux) &&
						!strings.Contains(l, "Initialize system services") &&
						!strings.Contains(l, "Session initialization") &&
						!strings.Contains(l, "disown") {
						clean = append(clean, l)
					}
				}
				os.WriteFile(rc, []byte(strings.Join(clean, "\n")), 0644)
			}
		}
	}

	os.RemoveAll(constants.PersistenceDir_Linux)

	return nil
}
