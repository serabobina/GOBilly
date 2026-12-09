package ffmpeg

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
)

var installMu sync.Mutex

// Install downloads a static ffmpeg binary to a fixed path shared by the
// camera, microphone and screen controllers. Concurrent installs are
// serialized, the HTTP status is validated (an error page must not become
// the "binary"), and the download lands via a temp file + rename so
// readers never see a half-written executable.
func Install(dir, path, url string, chmod func(string)) error {
	installMu.Lock()
	defer installMu.Unlock()

	// Another controller may have completed the install while we waited.
	if info, err := os.Stat(path); err == nil && info.Size() > 0 {
		return nil
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".ffmpeg_dl_*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	resp, err := http.Get(url)
	if err != nil {
		tmp.Close()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return fmt.Errorf("ffmpeg download failed with status: %d", resp.StatusCode)
	}

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	if chmod != nil {
		chmod(tmpPath)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		// Windows rename-over-existing can fail; replace then retry.
		if rmErr := os.Remove(path); rmErr != nil && !os.IsNotExist(rmErr) {
			return err
		}
		if err := os.Rename(tmpPath, path); err != nil {
			return err
		}
	}

	return nil
}
