// Package logger builds the application's structured slog logger.
//
// Production emits JSON; development emits human-readable text. The logger is
// created once in the bootstrap and passed explicitly to everything that needs
// it — no package-level logger, no global state.
package logger

import (
	"log/slog"
	"os"

	"github.com/rundock-dev/go-template/internal/config"
)

// New builds a *slog.Logger from configuration.
func New(cfg config.LogConfig) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level:     parseLevel(cfg.Level),
		AddSource: true,
	}

	var handler slog.Handler
	if cfg.Format == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(handler)
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
