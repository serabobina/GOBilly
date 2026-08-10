//go:build linux

package camera

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

type linuxCamera struct{}

func newCameraController() CameraController {
	return &linuxCamera{}
}

func (c *linuxCamera) GetDevices() ([]CameraDevice, error) {
	matches, err := filepath.Glob("/dev/video*")
	if err != nil {
		return nil, err
	}

	var devices []CameraDevice
	for i, match := range matches {
		devices = append(devices, CameraDevice{
			ID:   i,
			Name: match,
		})
	}

	return devices, nil
}

func (c *linuxCamera) CapturePhoto(deviceID int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	tmpFile := os.TempDir() + "/cam_photo_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".jpg"
	defer os.Remove(tmpFile)

	cmd := exec.Command("ffmpeg", "-y", "-f", "video4linux2", "-i", devices[deviceID].Name, "-vframes", "1", tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}

func (c *linuxCamera) RecordVideo(deviceID int, durationSec int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	tmpFile := os.TempDir() + "/cam_video_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".mp4"
	defer os.Remove(tmpFile)

	cmd := exec.Command("ffmpeg", "-y", "-f", "video4linux2", "-i", devices[deviceID].Name, "-t", strconv.Itoa(durationSec), tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
