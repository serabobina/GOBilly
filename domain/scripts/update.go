package scripts

import (
	"Billy/domain/errs"
	"Billy/domain/storage"
	"encoding/base64"
	"fmt"
)

var (
	linux_update_script   = "(sleep 20 && %s) &"
	windows_update_script = "start \"\" /b cmd /c \"timeout /t 60 /nobreak > nul & start /b %s\""
	start                 = "[START]"
	end                   = "[END]"
)

func GetUpdateScript(storage storage.CloudStorage, link, platform string) string {
	installation_script := GetInstallationScript(storage, link, platform)

	sample_time_script := linux_update_script
	if platform == "windows" {
		sample_time_script = windows_update_script
		installation_script = validateScript(installation_script)
	}

	installation_script = fmt.Sprintf(sample_time_script, installation_script)

	update_script_with_marks := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s%s%s", start, installation_script, end)))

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
