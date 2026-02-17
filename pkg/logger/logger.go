package logger

import (
	"context"
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

func New() *Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	return &Logger{
		Logger: slog.New(handler),
	}
}

func (l *Logger) WithContext(ctx context.Context) *slog.Logger {
	// Extract RequestID from context if available
	// specific implementation depends on how RequestID is stored
	return l.Logger
}
