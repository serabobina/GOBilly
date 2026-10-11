package scripts

import (
	"Billy/domain/errs"
	"Billy/domain/storage"
	"encoding/base64"
	"fmt"

	"golang.org/x/text/encoding/unicode"
)

var (
	update_script_linux   = "(sleep 7 && %s) &"
	update_script_windows = `Start-Sleep -Seconds 7; %s`
	start                 = "[START]"
	end                   = "[END]"
)

func GetUpdateData(storage storage.CloudStorage, link, platform string) string {
	installation_script := GetInstallationScript(storage, link, platform)

	update_script := update_script_linux
	if platform == "windows" {
		update_script = update_script_windows
	}

	update_script = fmt.Sprintf(update_script, installation_script)
	update_script = runInBackgroungWithExit(update_script, platform)

	if platform == "windows" {
		encoder := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
		b, _ := encoder.NewEncoder().Bytes([]byte(update_script))
		update_script = base64.StdEncoding.EncodeToString(b)
		update_script = "powershell -NoProfile -EncodedCommand " + update_script

	}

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
