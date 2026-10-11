//go:build windows

package shell

import (
	"context"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
)

type windowsShell struct{}

func newShellController() ShellController {
	return &windowsShell{}
}

func (s *windowsShell) Execute(ctx context.Context, command string, out bool, newProcess bool) (string, error) {
	script := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; " + command

	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	if newProcess {
		cmd.SysProcAttr = &windows.SysProcAttr{
			HideWindow:    true,
			CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
		}
	}

	if out {
		out, err := cmd.CombinedOutput()

		validUTF8String := strings.ToValidUTF8(string(out), "")
		validUTF8String = strings.ReplaceAll(validUTF8String, "\r", "")

		if err != nil {
			validUTF8String = cleanPowerShellError(validUTF8String)
		}

		return validUTF8String, err
	}
	return "", cmd.Start()
}

func cleanPowerShellError(errStr string) string {
	lines := strings.Split(errStr, "\n")
	var cleanLines []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "строка:") ||
			strings.HasPrefix(trimmed, "At line:") ||
			strings.HasPrefix(trimmed, "+") ||
			strings.HasPrefix(trimmed, "CategoryInfo") {
			break
		}
		if trimmed != "" {
			cleanLines = append(cleanLines, trimmed)
		}
	}

	if len(cleanLines) == 0 {
		return errStr
	}

	return strings.Join(cleanLines, "\n")
}
