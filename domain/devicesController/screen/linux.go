//go:build linux

package screen

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type linuxScreen struct{}

func newScreenController() ScreenController {
	return &linuxScreen{}
}

func (s *linuxScreen) GetResolution() (width, height int, err error) {
	cmd := exec.Command("xrandr", "--current")
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, err
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, " connected") {
			parts := strings.Fields(line)
			for _, part := range parts {
				if strings.Contains(part, "x") && !strings.Contains(part, "+") {
					res := strings.Split(part, "x")
					if len(res) == 2 {
						width, _ = strconv.Atoi(res[0])
						height, _ = strconv.Atoi(res[1])
						return width, height, nil
					}
				}
			}
		}
	}

	return 0, 0, nil
}

func (s *linuxScreen) Capture() ([]byte, error) {
	methods := []string{"gnome-screenshot", "import"}

	for _, method := range methods {
		if _, err := exec.LookPath(method); err == nil {
			tmpFile := os.TempDir() + "/screenshot_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".png"
			defer os.Remove(tmpFile)

			var cmd *exec.Cmd
			if method == "gnome-screenshot" {
				cmd = exec.Command("gnome-screenshot", "-f", tmpFile)
			} else {
				cmd = exec.Command("import", "-window", "root", tmpFile)
			}

			if err := cmd.Run(); err == nil {
				return os.ReadFile(tmpFile)
			}
		}
	}

	return nil, nil
}
