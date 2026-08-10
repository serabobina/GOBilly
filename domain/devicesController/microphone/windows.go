//go:build windows

package microphone

import (
	"fmt"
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

func (m *windowsMicrophone) GetDevices() ([]MicrophoneDevice, error) {
	script := `
$devices = Get-WmiObject Win32_PnPEntity | Where-Object { $_.ClassGuid -eq "{4d36e96c-e325-11ce-bfc1-08002be10318}" -and $_.Name -like "*Microphone*" }
$devices | ForEach-Object { $_.DeviceID + "|||" + $_.Name }
`
	cmd := exec.Command("powershell", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var devices []MicrophoneDevice
	lines := strings.Split(string(output), "\n")

	for i, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|||")
		if len(parts) >= 2 {
			devices = append(devices, MicrophoneDevice{
				ID:   i,
				Name: strings.TrimSpace(parts[1]),
			})
		}
	}

	if len(devices) == 0 {
		devices = append(devices, MicrophoneDevice{ID: 0, Name: "Default Microphone"})
	}

	return devices, nil
}

func (m *windowsMicrophone) Record(deviceID int, durationSec int) ([]byte, error) {
	tmpFile := os.TempDir() + "\\mic_recording_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".wav"
	defer os.Remove(tmpFile)

	script := fmt.Sprintf(`
Add-Type -AssemblyName System.Windows.Forms
$script:recorder = New-Object -ComObject "Audio.AudioRecorder"
$script:recorder.FileName = '%s'
$script:recorder.Format = "WAV"
$script:recorder.Start()
Start-Sleep -Seconds %d
$script:recorder.Stop()
$script:recorder = $null
`, tmpFile, durationSec)

	cmd := exec.Command("powershell", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
