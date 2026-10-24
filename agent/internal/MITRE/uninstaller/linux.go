//go:build linux

package uninstaller

import (
	"Billy/domain/constants"
	"log/slog"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
)

type linuxUninstaller struct{}

func newUninstaller() Uninstaller {
	return &linuxUninstaller{}
}

func (u *linuxUninstaller) Uninstall() error {
	isRoot := os.Geteuid() == 0
	serviceName := "systemd-helper.service"

	if isRoot {
		exec.Command("systemctl", "stop", serviceName).Run()
		exec.Command("systemctl", "disable", serviceName).Run()
	} else {
		exec.Command("systemctl", "--user", "stop", serviceName).Run()
		exec.Command("systemctl", "--user", "disable", serviceName).Run()
	}

	if killErr := killRunningInstances(); killErr != nil {
		slog.Warn("selfdelete: failed to kill running instances",
			slog.String("error", killErr.Error()),
		)
	}

	autostartFiles := []string{
		filepath.Join(homeDir(), ".config", "autostart", "gnome-settings-daemon.desktop"),
		"/etc/xdg/autostart/gnome-settings-daemon.desktop",
	}
	for _, f := range autostartFiles {
		os.Remove(f)
	}

	if isRoot {
		os.Remove(filepath.Join("/etc/systemd/system", serviceName))
		exec.Command("systemctl", "daemon-reload").Run()
	} else {
		os.Remove(filepath.Join(homeDir(), ".config", "systemd", "user", serviceName))
		os.Remove(filepath.Join(homeDir(), ".config", "systemd", "user", "default.target.wants", serviceName))
		exec.Command("systemctl", "--user", "daemon-reload").Run()
	}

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

	os.Remove(filepath.Join("/etc/cron.d", "sys-helper"))

	rcFiles := []string{
		filepath.Join(homeDir(), ".bashrc"),
		filepath.Join(homeDir(), ".zshrc"),
		filepath.Join(homeDir(), ".profile"),
		filepath.Join(homeDir(), ".config", "fish", "config.fish"),
	}

	for _, rc := range rcFiles {
		data, err := os.ReadFile(rc)
		if err == nil && strings.Contains(string(data), constants.HiddenPath_Linux) {
			lines := strings.Split(string(data), "\n")
			var clean []string
			for _, l := range lines {
				if !strings.Contains(l, constants.HiddenPath_Linux) &&
					!strings.Contains(l, "Initialize system services") &&
					!strings.Contains(l, "Session initialization") {
					clean = append(clean, l)
				}
			}
			os.WriteFile(rc, []byte(strings.Join(clean, "\n")), 0644)
		}
	}

	os.Remove(filepath.Join("/etc/profile.d", "01-sys-session.sh"))

	os.RemoveAll(constants.PersistenceDir_Linux)

	return nil
}

func homeDir() string {
	if os.Geteuid() == 0 {
		if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
			if u, err := user.Lookup(sudoUser); err == nil {
				return u.HomeDir
			}
		}
	}
	home, _ := os.UserHomeDir()
	return home
}

func killRunningInstances() error {
	selfExe, _ := os.Readlink("/proc/self/exe")

	entries, err := os.ReadDir("/proc")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pid := entry.Name()

		if selfExe != "" {
			if exe, err := os.Readlink("/proc/" + pid + "/exe"); err == nil && exe == selfExe {
				continue
			}
		}

		cmdline, err := os.ReadFile("/proc/" + pid + "/cmdline")
		if err != nil {
			continue
		}
		if !strings.Contains(string(cmdline), constants.HiddenPath_Linux) {
			continue
		}

		kill := exec.Command("kill", "-9", pid)
		if err := kill.Run(); err != nil {
			slog.Debug("selfdelete: failed to kill process",
				slog.String("pid", pid),
				slog.String("error", err.Error()),
			)
		} else {
			slog.Info("selfdelete: killed running instance", slog.String("pid", pid))
		}
	}

	return nil
}
