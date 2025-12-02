package logger

import (
	"log/slog"
	"os"
)

// New builds a structured logger with a fixed service field.
func New(service string) *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(handler).With("service", service)
}
