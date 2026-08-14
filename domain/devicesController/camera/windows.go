//go:build windows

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
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

type windowsCamera struct{}

func newCameraController() CameraController {
	return &windowsCamera{}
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

func (c *windowsCamera) InstallFFmpeg() error {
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

func (c *windowsCamera) GetDevices() ([]CameraDevice, error) {
	script := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$devices = Get-PnpDevice | Where-Object { $_.Class -eq "Camera" -or $_.Class -eq "Image" -or $_.FriendlyName -match "Webcam|Camera|Камера|Video" }
$devices | Select-Object -Unique FriendlyName | ForEach-Object { $_.FriendlyName }
`
	cmd := exec.Command("powershell", "-NoProfile", "-Command", script)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var devices []CameraDevice
	cleanOutput := strings.ReplaceAll(string(output), "\r", "")
	lines := strings.Split(cleanOutput, "\n")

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

	if len(devices) == 0 {
		return nil, fmt.Errorf("no camera devices found")
	}

	return devices, nil
}

func (c *windowsCamera) CapturePhoto(ctx context.Context, deviceID int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	bin, err := getFFmpegPath()
	if err != nil {
		return nil, err
	}

	tmpFile := os.TempDir() + "\\cam_photo_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".jpg"
	defer os.Remove(tmpFile)

	cmd := exec.CommandContext(ctx, bin, "-y", "-f", "dshow", "-i", `video=`+devices[deviceID].Name, "-vframes", "1", tmpFile)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}

func (c *windowsCamera) RecordVideo(ctx context.Context, deviceID int, durationSec int) ([]byte, error) {
	devices, err := c.GetDevices()
	if err != nil || len(devices) <= deviceID {
		return nil, fmt.Errorf("invalid device id")
	}

	bin, err := getFFmpegPath()
	if err != nil {
		return nil, err
	}

	tmpFile := os.TempDir() + "\\cam_video_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".mp4"
	defer os.Remove(tmpFile)

	cmd := exec.CommandContext(ctx, bin, "-y", "-f", "dshow", "-i", `video=`+devices[deviceID].Name, "-t", strconv.Itoa(durationSec), tmpFile)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
