package logs

import (
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/duddy57/sperium/internal/plataform/config"
)

// New returns a JSON logger tagged with the service name, writing to
// stdout. The level comes from LOG_LEVEL (debug, info, warn, error),
// defaulting to info when unset or invalid.
func New(service string) *slog.Logger {
	return NewWithWriter(service, os.Stdout)
}

// NewWithWriter returns a JSON logger tagged with the service name, writing to w.
func NewWithWriter(service string, w io.Writer) *slog.Logger {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:       levelFromEnv(),
		AddSource:   true,
		ReplaceAttr: utc,
	})

	logger := slog.New(handler).With("service", service)
	slog.SetDefault(logger)

	return logger
}

func levelFromEnv() slog.Level {
	switch strings.ToLower(config.String("LOG_LEVEL", "")) {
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

func utc(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		a.Value = slog.StringValue(a.Value.Time().UTC().Format("2006-01-02T15:04:05.000Z"))
	}

	return a
}
