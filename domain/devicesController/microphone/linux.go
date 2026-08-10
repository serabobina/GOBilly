//go:build linux

package microphone

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type linuxMicrophone struct{}

func newMicrophoneController() MicrophoneController {
	return &linuxMicrophone{}
}

func (m *linuxMicrophone) GetDevices() ([]MicrophoneDevice, error) {
	cmd := exec.Command("arecord", "-l")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var devices []MicrophoneDevice
	lines := strings.Split(string(output), "\n")
	deviceIndex := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "card") && strings.Contains(line, "device") {
			parts := strings.Split(line, ",")
			if len(parts) >= 2 {
				devices = append(devices, MicrophoneDevice{
					ID:   deviceIndex,
					Name: strings.TrimSpace(parts[1]),
				})
				deviceIndex++
			}
		}
	}

	if len(devices) == 0 {
		devices = append(devices, MicrophoneDevice{ID: 0, Name: "default"})
	}

	return devices, nil
}

func (m *linuxMicrophone) Record(deviceID int, durationSec int) ([]byte, error) {
	tmpFile := os.TempDir() + "/mic_recording_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".wav"
	defer os.Remove(tmpFile)

	var args []string
	if deviceID == 0 {
		args = []string{"-d", strconv.Itoa(durationSec), "-f", "cd", "-t", "wav", tmpFile}
	} else {
		args = []string{"-D", "plughw:" + strconv.Itoa(deviceID) + ",0", "-d", strconv.Itoa(durationSec), "-f", "cd", "-t", "wav", tmpFile}
	}

	cmd := exec.Command("arecord", args...)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
