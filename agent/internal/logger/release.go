//go:build !debug

package logger

import (
	"io"
)

func Setup() {}

func DebugSink() io.Writer {
	return nil
}
