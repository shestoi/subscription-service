package logger

import (
	"log/slog"
	"os"
)

// New создает JSON-логгер приложения.
func New() *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	return slog.New(handler)
}
