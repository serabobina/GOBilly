package scripts

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/text/encoding/unicode"
)

var (
	base64_script_linux   = "echo \"%s\" | base64 -d | bash"
	base64_script_windows = "powershell -EncodedCommand %s"

	backgoundWithExit_linux_script   = `%s`
	backgoundWithExit_windows_script = `powershell -Command "Set-Content -Path 'file.bat' -Value '@echo off', '%s', 'del /f /q file.bat'"; start /b "" file.bat; exit`
)

func wrapWithBase64(script string, platform string) string {
	if platform == "windows" {
		encoder := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
		encoded_bytes, _ := encoder.NewEncoder().Bytes([]byte(script))
		encoded_script := base64.StdEncoding.EncodeToString(encoded_bytes)
		return fmt.Sprintf(base64_script_windows, encoded_script)

	} else {
		encoded_script := base64.StdEncoding.EncodeToString([]byte(script))
		return fmt.Sprintf(base64_script_linux, encoded_script)
	}
}

func runInBackgroungWithExit(script string, platform string) string {
	backgoundWithExit_script := backgoundWithExit_linux_script
	if platform == "windows" {
		backgoundWithExit_script = backgoundWithExit_windows_script
	}

	script = validateQuotes(script)

	return fmt.Sprintf(backgoundWithExit_script, script)
}
