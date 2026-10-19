//go:build debug

package logger

import (
	"Billy/domain/constants"
	"io"
	"log/slog"
	"os"
	"sync"
)

var (
	sinkOnce sync.Once
	sinkFile io.Writer
)

func Setup() {
	Init(Config{
		Level:     slog.LevelDebug,
		AddSource: true,
		JSON:      false,
		Output:    DebugSink(),
	})
}

func DebugSink() io.Writer {
	sinkOnce.Do(func() {
		f, err := os.OpenFile(constants.DebugLogFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			sinkFile = os.Stdout
			return
		}
		sinkFile = f
	})
	return sinkFile
}
