//go:build windows

package camera

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

type windowsCamera struct{}

func newCameraController() CameraController {
	return &windowsCamera{}
}

func (c *windowsCamera) GetDevices() ([]CameraDevice, error) {
	script := `
$devices = Get-PnpDevice | Where-Object { $_.Class -eq "Camera" -or $_.Class -eq "Image" }
$devices | ForEach-Object { $_.FriendlyName }
`
	cmd := exec.Command("powershell", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var devices []CameraDevice
	lines := strings.Split(string(output), "\n")

	id := 0
	for _, line := range lines {
		name := strings.TrimSpace(line)
		if name != "" {
			devices = append(devices, CameraDevice{
				ID:   id,
				Name: name,
			})
			id++
		}
	}

	return devices, nil
}

func (c *windowsCamera) CapturePhoto(deviceID int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	tmpFile := os.TempDir() + "\\cam_photo_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".jpg"
	defer os.Remove(tmpFile)

	cmd := exec.Command("ffmpeg", "-y", "-f", "dshow", "-i", `video=`+devices[deviceID].Name, "-vframes", "1", tmpFile)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}

func (c *windowsCamera) RecordVideo(deviceID int, durationSec int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	tmpFile := os.TempDir() + "\\cam_video_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".mp4"
	defer os.Remove(tmpFile)

	cmd := exec.Command("ffmpeg", "-y", "-f", "dshow", "-i", `video=`+devices[deviceID].Name, "-t", strconv.Itoa(durationSec), tmpFile)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
