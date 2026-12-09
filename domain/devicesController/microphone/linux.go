//go:build linux

package microphone

import (
	"Billy/domain/constants"
	"Billy/domain/errs"
	"Billy/domain/ffmpeg"
	"context"
	"fmt"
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
	return ffmpeg.Install(constants.FFmpegDir_Linux, constants.FFmpegPath_Linux, constants.FFmpegURL_Linux, func(p string) { os.Chmod(p, 0755) })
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
			// Line format: "card 0: PCH [HDA Intel PCH], device 0: ALC [ALC]"
			// The Name must be the ALSA hw selector "card,device" so Record
			// addresses the same device the operator picked, regardless of
			// list position or non-contiguous card numbering.
			cardNum, cardErr := parseNumAfter(line, "card")
			devNum, devErr := parseNumAfter(line, "device")
			if cardErr != nil || devErr != nil {
				continue
			}

			parts := strings.Split(line, ",")
			name := line
			if len(parts) >= 2 {
				name = strings.TrimSpace(parts[1])
			}

			devices = append(devices, MicrophoneDevice{
				ID:   deviceIndex,
				Name: fmt.Sprintf("hw:%d,%d (%s)", cardNum, devNum, name),
			})
			deviceIndex++
		}
	}

	if len(devices) == 0 {
		return nil, fmt.Errorf("no microphone devices found")
	}

	return devices, nil
}

func parseNumAfter(s, prefix string) (int, error) {
	idx := strings.Index(s, prefix)
	if idx < 0 {
		return 0, fmt.Errorf("%s not found", prefix)
	}
	rest := strings.TrimSpace(s[idx+len(prefix):])
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return 0, fmt.Errorf("no number after %s", prefix)
	}
	numStr := strings.TrimSuffix(fields[0], ":")
	return strconv.Atoi(numStr)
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

	// Name is "hw:<card>,<device> (desc)"; ffmpeg accepts the plughw form.
	deviceName := "plug" + strings.SplitN(devices[deviceID].Name, " ", 2)[0]
	cmd := exec.CommandContext(ctx, bin, "-y", "-f", "alsa", "-i", deviceName, "-t", strconv.Itoa(durationSec), tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
