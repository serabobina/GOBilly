package scripts

import (
	"Billy/domain/errs"
	"Billy/domain/storage"
	"encoding/base64"
	"fmt"
)

var (
	update_script_linux   = "(sleep 20 && %s) &"
	update_script_windows = `Start-Process cmd.exe -ArgumentList "/c start-sleep -seconds 60; Start-Process '%s'" -WindowStyle Hidden`
	start                 = "[START]"
	end                   = "[END]"
)

func GetUpdateData(storage storage.CloudStorage, link, platform string) string {
	installation_script := GetInstallationScript(storage, link, platform)

	update_script := update_script_linux
	if platform == "windows" {
		update_script = update_script_windows
	}

	update_script = wrapWithBase64(fmt.Sprintf(update_script, installation_script), platform)

	update_script_with_marks := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s%s%s", start, update_script, end)))

	return update_script_with_marks

}

func GetUpdateCommandFromScript(script string) (string, error) {
	s, err := base64.StdEncoding.DecodeString(script)
	if err != nil {
		return "", errs.ErrUpdateScriptsInvalidScript
	}

	if len(s) <= len(start)+len(end) {
		return "", errs.ErrUpdateScriptsInvalidScript
	}

	if string(s[:len(start)]) == start && string(s[len(s)-len(end):]) == end {
		return string(s[len(start) : len(s)-len(end)]), nil
	}
	return "", errs.ErrUpdateScriptsInvalidScript
}
