//go:build linux

package camera

import (
	"Billy/domain/constants"
	"Billy/domain/errs"
	"context"
	"fmt"
	"io"
	"net/http"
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

func getFFmpegPath() (string, error) {
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path, nil
	}
	if _, err := os.Stat(constants.FFmpegPath_Linux); err == nil {
		return constants.FFmpegPath_Linux, nil
	}

	return "", errs.ErrDeviceControllerFFmpegNotFound
}

func (c *linuxCamera) InstallFFmpeg() error {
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

	if len(devices) == 0 {
		return nil, fmt.Errorf("no camera devices found")
	}

	return devices, nil
}

func (c *linuxCamera) CapturePhoto(ctx context.Context, deviceID int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	bin, err := getFFmpegPath()
	if err != nil {
		return nil, err
	}

	tmpFile := os.TempDir() + "/cam_photo_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".jpg"
	defer os.Remove(tmpFile)

	cmd := exec.CommandContext(ctx, bin, "-y", "-f", "video4linux2", "-i", devices[deviceID].Name, "-vframes", "1", tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}

func (c *linuxCamera) RecordVideo(ctx context.Context, deviceID int, durationSec int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	bin, err := getFFmpegPath()
	if err != nil {
		return nil, err
	}

	tmpFile := os.TempDir() + "/cam_video_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".mp4"
	defer os.Remove(tmpFile)

	cmd := exec.CommandContext(ctx, bin, "-y", "-f", "video4linux2", "-i", devices[deviceID].Name, "-t", strconv.Itoa(durationSec), tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
