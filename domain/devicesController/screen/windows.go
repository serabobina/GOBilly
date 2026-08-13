//go:build windows

package screen

import (
	"Billy/domain/constants"
	"Billy/domain/errs"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"time"

	"golang.org/x/sys/windows"
)

var (
	user32               = windows.NewLazyDLL("user32.dll")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
)

type windowsScreen struct{}

func newScreenController() ScreenController {
	return &windowsScreen{}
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

func (s *windowsScreen) InstallFFmpeg() error {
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

func (s *windowsScreen) GetResolution() (width, height int, err error) {
	w, _, _ := procGetSystemMetrics.Call(0)
	h, _, _ := procGetSystemMetrics.Call(1)
	return int(w), int(h), nil
}

func (s *windowsScreen) Capture() ([]byte, error) {
	bin, err := getFFmpegPath()
	if err != nil {
		return nil, err
	}

	tmpFile := os.TempDir() + "\\screenshot_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".png"
	defer os.Remove(tmpFile)

	cmd := exec.Command(bin, "-y", "-f", "gdigrab", "-i", "desktop", "-vframes", "1", tmpFile)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return os.ReadFile(tmpFile)
}
