// Package logging centralizes configuration for structured logging helpers.
package logging

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// New configures a slog.Logger using the requested level.
func New(level string) (*slog.Logger, error) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLevel(level),
	})
	return slog.New(handler), nil
}

func parseLevel(val string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "info", "":
		return slog.LevelInfo
	default:
		fmt.Fprintf(os.Stderr, "unknown log level %q, defaulting to info\n", val)
		return slog.LevelInfo
	}
}
