package scripts

import (
	"encoding/base64"
	"fmt"
)

var base64_script_linux = "echo \"%s\" | base64 -d | bash"
var base64_script_windows = "powershell -EncodedCommand %s"

func wrapWithBase64(script string, platform string) string {
	base64_script := base64_script_linux
	if platform == "windows" {
		base64_script = base64_script_windows
	}

	encoded_script := base64.StdEncoding.EncodeToString([]byte(script))

	return fmt.Sprintf(base64_script, encoded_script)
}
