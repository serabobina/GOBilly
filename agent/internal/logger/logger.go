package logger

import (
	"io"
	"log/slog"
	"os"
)

var (
	Default *slog.Logger
)

type Config struct {
	Level     slog.Level
	AddSource bool
	JSON      bool
	Output    io.Writer
}

func Init(cfg Config) {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}

	opts := &slog.HandlerOptions{
		Level:     cfg.Level,
		AddSource: cfg.AddSource,
	}

	var handler slog.Handler
	if cfg.JSON {
		handler = slog.NewJSONHandler(cfg.Output, opts)
	} else {
		handler = slog.NewTextHandler(cfg.Output, opts)
	}

	Default = slog.New(handler)
	slog.SetDefault(Default)
}

func InitDefault() {
	Init(Config{
		Level:     slog.LevelInfo,
		AddSource: false,
		JSON:      false,
		Output:    os.Stdout,
	})
}

func Debug(msg string, args ...interface{}) {
	slog.Debug(msg, args...)
}

func Info(msg string, args ...interface{}) {
	slog.Info(msg, args...)
}

func Warn(msg string, args ...interface{}) {
	slog.Warn(msg, args...)
}

func Error(msg string, args ...interface{}) {
	slog.Error(msg, args...)
}
