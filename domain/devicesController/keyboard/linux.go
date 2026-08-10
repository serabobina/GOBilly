//go:build linux

package keyboard

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type linuxKeyboard struct{}

func newKeyboardController() KeyboardController {
	return &linuxKeyboard{}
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

func (k *linuxKeyboard) PressKeyCombination(keys string) error {
	if err := checkX11(); err != nil {
		return err
	}
	if err := checkTool("xdotool"); err != nil {
		return err
	}

	keyParts := strings.Split(keys, "+")

	for _, key := range keyParts[:len(keyParts)-1] {
		exec.Command("xdotool", "keydown", key).Run()
	}

	exec.Command("xdotool", "key", keyParts[len(keyParts)-1]).Run()

	for _, key := range keyParts[:len(keyParts)-1] {
		exec.Command("xdotool", "keyup", key).Run()
	}

	return nil
}

func (k *linuxKeyboard) TypeText(text string) error {
	if err := checkX11(); err != nil {
		return err
	}
	if err := checkTool("xdotool"); err != nil {
		return err
	}

	return exec.Command("xdotool", "type", "--delay", "10", text).Run()
}

func (k *linuxKeyboard) BlockKeyboard(block bool) error {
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
		if strings.Contains(strings.ToLower(line), "keyboard") {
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
