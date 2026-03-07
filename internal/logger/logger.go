package logger

import (
	"log/slog"
	"os"
)

type Logger = slog.Logger

func New(appName, environment string) *Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	return slog.New(handler).With(
		slog.String("app", appName),
		slog.String("env", environment),
	)
}
