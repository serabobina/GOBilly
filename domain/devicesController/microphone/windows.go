//go:build windows

package microphone

import (
	"Billy/domain/constants"
	"Billy/domain/errs"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

type windowsMicrophone struct{}

func newMicrophoneController() MicrophoneController {
	return &windowsMicrophone{}
}

func getFFmpegPath() (string, error) {
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path, nil
	}
	if _, err := os.Stat(constants.FFmpegPath_Windows); err == nil {
		return constants.FFmpegPath_Windows, nil
	}

	return "", errs.ErrDeviceControllerFFmpegNotFound
}

func (m *windowsMicrophone) InstallFFmpeg() error {
	os.MkdirAll(constants.FFmpegDir_Windows, 0755)

	resp, err := http.Get(constants.FFmpegURL_Windows)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(constants.FFmpegPath_Windows)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return err
	}

	return nil
}

func (m *windowsMicrophone) GetDevices() ([]MicrophoneDevice, error) {
	script := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$devices = Get-WmiObject Win32_PnPEntity | Where-Object { $_.ClassGuid -eq "{4d36e96c-e325-11ce-bfc1-08002be10318}" -or $_.ClassGuid -eq "{c166523c-fe0c-4a94-a586-f1a80cfbbf3e}" }
$devices | Where-Object { $_.Name -match "Microphone|Микрофон|Mic|Capture|Audio|Headset|Webcam|USB PnP|Sound" } | Select-Object -Unique Name | ForEach-Object { [guid]::NewGuid().ToString() + "|||" + $_.Name }
`
	cmd := exec.Command("powershell", "-NoProfile", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var devices []MicrophoneDevice

	cleanOutput := strings.ReplaceAll(string(output), "\r", "")
	lines := strings.Split(cleanOutput, "\n")

	id := 0
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|||")
		if len(parts) >= 2 {
			name := strings.TrimSpace(parts[1])
			if name != "" {
				devices = append(devices, MicrophoneDevice{
					ID:   id,
					Name: name,
				})
				id++
			}
		}
	}

	if len(devices) == 0 {
		return nil, fmt.Errorf("no microphone devices found")
	}

	return devices, nil
}

func (m *windowsMicrophone) Record(ctx context.Context, deviceID int, durationSec int) ([]byte, error) {
	devices, err := m.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	bin, err := getFFmpegPath()
	if err != nil {
		return nil, err
	}

	tmpFile := os.TempDir() + "\\mic_recording_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".wav"
	defer os.Remove(tmpFile)

	cmd := exec.CommandContext(ctx, bin, "-y", "-f", "dshow", "-i", `audio=`+devices[deviceID].Name, "-t", strconv.Itoa(durationSec), tmpFile)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
