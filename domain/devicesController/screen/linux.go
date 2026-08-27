//go:build linux

package screen

import (
	"Billy/domain/constants"
	"Billy/domain/errs"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type linuxScreen struct{}

func newScreenController() ScreenController {
	return &linuxScreen{}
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

func (s *linuxScreen) InstallFFmpeg() error {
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

func (s *linuxScreen) GetResolution() (width, height int, err error) {
	data, err := os.ReadFile("/sys/class/graphics/fb0/virtual_size")
	if err == nil {
		parts := strings.Split(strings.TrimSpace(string(data)), ",")
		if len(parts) == 2 {
			w, _ := strconv.Atoi(parts[0])
			h, _ := strconv.Atoi(parts[1])
			if w > 0 && h > 0 {
				return w, h, nil
			}
		}
	}

	cmd := exec.Command("xrandr", "--current")
	output, err := cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, " connected") {
				parts := strings.Fields(line)
				for _, part := range parts {
					if strings.Contains(part, "x") && strings.Contains(part, "+") {
						resStr := strings.Split(part, "+")[0]
						dims := strings.Split(resStr, "x")
						if len(dims) == 2 {
							w, _ := strconv.Atoi(dims[0])
							h, _ := strconv.Atoi(dims[1])
							if w > 0 && h > 0 {
								return w, h, nil
							}
						}
					}
				}
			}
		}
	}

	return 0, 0, fmt.Errorf("failed to determine screen resolution")
}

func (s *linuxScreen) Capture() ([]byte, error) {
	tmpFile, err := os.CreateTemp("", "screenshot_*.png")
	if err != nil {
		return nil, err
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	isWayland := os.Getenv("XDG_SESSION_TYPE") == "wayland"

	if !isWayland {
		ffmpegBin, err := getFFmpegPath()
		if err == nil {
			display := os.Getenv("DISPLAY")
			if display == "" {
				display = ":0.0"
			}

			cmd := exec.Command(ffmpegBin, "-y", "-f", "x11grab", "-i", display, "-vframes", "1", tmpPath)
			if err := cmd.Run(); err == nil {
				return os.ReadFile(tmpPath)
			}
		}
	}

	spectacleBin, err := exec.LookPath("spectacle")
	if err == nil {
		cmd := exec.Command(spectacleBin, "-b", "-n", "-o", tmpPath)
		if err := cmd.Run(); err == nil {
			return os.ReadFile(tmpPath)
		}
	}

	grimBin, err := exec.LookPath("grim")
	if err == nil {
		cmd := exec.Command(grimBin, tmpPath)
		if err := cmd.Run(); err == nil {
			return os.ReadFile(tmpPath)
		}
	}

	if !isWayland {
		scrotBin, err := exec.LookPath("scrot")
		if err == nil {
			cmd := exec.Command(scrotBin, "-z", tmpPath)
			if err := cmd.Run(); err == nil {
				return os.ReadFile(tmpPath)
			}
		}

		maimBin, err := exec.LookPath("maim")
		if err == nil {
			cmd := exec.Command(maimBin, tmpPath)
			if err := cmd.Run(); err == nil {
				return os.ReadFile(tmpPath)
			}
		}
	}

	gnomeScreenshotBin, err := exec.LookPath("gnome-screenshot")
	if err == nil {
		cmd := exec.Command(gnomeScreenshotBin, "-f", tmpPath)
		if err := cmd.Run(); err == nil {
			return os.ReadFile(tmpPath)
		}
	}

	return nil, fmt.Errorf("all screenshot methods failed")
}
