package logger

import (
	"log/slog"
	"os"
)

// New builds a structured JSON logger. In development it uses a text handler
// with debug level for readability.
func New(env string) *slog.Logger {
	if env == "development" {
		h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
		return slog.New(h)
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(h)
}
