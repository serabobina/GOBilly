//go:build linux

package mouse

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type linuxMouse struct{}

func newMouseController() MouseController {
	return &linuxMouse{}
}

func checkX11() error {
	if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("DISPLAY") == "" {
		return fmt.Errorf("x11 session is required")
	}
	return nil
}

func checkTool(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("%s is not installed", name)
	}
	return nil
}

func (m *linuxMouse) GetPosition() (x, y int, err error) {
	if err := checkX11(); err != nil {
		return 0, 0, err
	}
	if err := checkTool("xdotool"); err != nil {
		return 0, 0, err
	}

	cmd := exec.Command("xdotool", "getmouselocation")
	output, err := cmd.Output()
	if err != nil {
		return 0, 0, err
	}

	parts := strings.Fields(string(output))
	for _, part := range parts {
		if strings.HasPrefix(part, "x:") {
			x, _ = strconv.Atoi(strings.TrimPrefix(part, "x:"))
		} else if strings.HasPrefix(part, "y:") {
			y, _ = strconv.Atoi(strings.TrimPrefix(part, "y:"))
		}
	}

	return x, y, nil
}

func (m *linuxMouse) MoveTo(x, y int) error {
	if err := checkX11(); err != nil {
		return err
	}
	if err := checkTool("xdotool"); err != nil {
		return err
	}

	return exec.Command("xdotool", "mousemove", strconv.Itoa(x), strconv.Itoa(y)).Run()
}

func (m *linuxMouse) Click(button string) error {
	if err := checkX11(); err != nil {
		return err
	}
	if err := checkTool("xdotool"); err != nil {
		return err
	}

	var btn int
	switch strings.ToLower(button) {
	case "left":
		btn = 1
	case "right":
		btn = 3
	case "middle":
		btn = 2
	default:
		return exec.Command("xdotool", "click", button).Run()
	}

	return exec.Command("xdotool", "click", strconv.Itoa(btn)).Run()
}

func (m *linuxMouse) DoubleClick() error {
	if err := m.Click("left"); err != nil {
		return err
	}
	return m.Click("left")
}

func (m *linuxMouse) PressDown() error {
	if err := checkX11(); err != nil {
		return err
	}
	if err := checkTool("xdotool"); err != nil {
		return err
	}

	return exec.Command("xdotool", "mousedown", "1").Run()
}

func (m *linuxMouse) ReleaseUp() error {
	if err := checkX11(); err != nil {
		return err
	}
	if err := checkTool("xdotool"); err != nil {
		return err
	}

	return exec.Command("xdotool", "mouseup", "1").Run()
}

func (m *linuxMouse) BlockMouse(block bool) error {
	if err := checkX11(); err != nil {
		return err
	}
	if err := checkTool("xinput"); err != nil {
		return err
	}

	cmd := exec.Command("xinput", "list", "--name-only")
	output, err := cmd.Output()
	if err != nil {
		return err
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		lowerLine := strings.ToLower(line)
		if strings.Contains(lowerLine, "mouse") || strings.Contains(lowerLine, "touchpad") {
			device := strings.TrimSpace(line)
			if device == "" {
				continue
			}

			action := "enable"
			if block {
				action = "disable"
			}

			exec.Command("xinput", action, device).Run()
		}
	}

	return nil
}
