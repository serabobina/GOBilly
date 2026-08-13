//go:build linux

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
)

type linuxMicrophone struct{}

func newMicrophoneController() MicrophoneController {
	return &linuxMicrophone{}
}

func getFFmpegPath() (string, error) {
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path, nil
	}
	if _, err := os.Stat(constants.FFmpegPath_Linux); err == nil {
		return constants.FFmpegPath_Linux, nil
	}

	return "", errs.ErrDeviceControllerFFmpegNotFound
}

func (m *linuxMicrophone) InstallFFmpeg() error {
	os.MkdirAll(constants.FFmpegDir_Linux, 0755)

	resp, err := http.Get(constants.FFmpegURL_Linux)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(constants.FFmpegPath_Linux)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return err
	}

	os.Chmod(constants.FFmpegPath_Linux, 0755)

	return nil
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
		return nil, fmt.Errorf("no microphone devices found")
	}

	return devices, nil
}

func (m *linuxMicrophone) Record(ctx context.Context, deviceID int, durationSec int) ([]byte, error) {
	devices, err := m.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	bin, err := getFFmpegPath()
	if err != nil {
		return nil, err
	}

	tmpFile := os.TempDir() + "/mic_recording_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".wav"
	defer os.Remove(tmpFile)

	deviceName := "plughw:" + strconv.Itoa(deviceID) + ",0"
	cmd := exec.CommandContext(ctx, bin, "-y", "-f", "alsa", "-i", deviceName, "-t", strconv.Itoa(durationSec), tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
