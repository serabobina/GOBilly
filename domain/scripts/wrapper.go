package scripts

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/text/encoding/unicode"
)

var (
	exit_script_linux   = "%s; exit"
	exit_script_windows = "%s; exit"

	base64_script_linux   = "echo \"%s\" | base64 -d | bash"
	base64_script_windows = "powershell -NoProfile -EncodedCommand %s"

	backgoundWithExit_linux_script   = `%s`
	backgoundWithExit_windows_script = `$si = New-Object System.Diagnostics.ProcessStartInfo; $si.FileName = 'powershell.exe'; $si.Arguments = '-NoProfile -EncodedCommand %s'; $si.UseShellExecute = $false; $si.CreateNoWindow = $true; [System.Diagnostics.Process]::Start($si) | Out-Null`
)

func encodeToBase64(script string, platform string) string {
	if platform == "windows" {
		encoder := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
		b, _ := encoder.NewEncoder().Bytes([]byte(script))
		return base64.StdEncoding.EncodeToString(b)
	}
	return base64.StdEncoding.EncodeToString([]byte(script))
}

func wrapWithBase64(script string, platform string) string {
	encoded_script := encodeToBase64(script, platform)
	if platform == "windows" {
		return fmt.Sprintf(base64_script_windows, encoded_script)
	}
	return fmt.Sprintf(base64_script_linux, encoded_script)
}

func runInBackgroungWithExit(script string, platform string) string {
	if platform == "windows" {
		payloadB64 := encodeToBase64(script, platform)
		launcher := fmt.Sprintf(backgoundWithExit_windows_script, payloadB64)
		launcherB64 := encodeToBase64(launcher, platform)
		return fmt.Sprintf(exit_script_windows,
			fmt.Sprintf(base64_script_windows, launcherB64))
	}

	return fmt.Sprintf(exit_script_linux,
		fmt.Sprintf(backgoundWithExit_linux_script,
			wrapWithBase64(script, platform)))
}
