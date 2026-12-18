// Package logging configures the service's structured logger.
package logging

import (
	"io"
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
	"golang.org/x/term"
	"strings"
	"time"
)

// New writes human-readable records in development and JSON elsewhere.
func New(out io.Writer, environment, level, service, version, gitSHA, hostname string) *slog.Logger {
	var min slog.Level
	switch strings.ToLower(level) {
	case "debug":
		min = slog.LevelDebug
	case "error":
		min = slog.LevelError
	default:
		min = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{Level: min, ReplaceAttr: redact}
	var handler slog.Handler
	if environment == "development" {
		handler = developmentHandler(out, min, supportsColor(out))
	} else {
		handler = slog.NewJSONHandler(out, opts)
	}
	return slog.New(handler).With("service", service, "env", environment, "version", version, "git_sha", gitSHA, "hostname", hostname)
}

func redact(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.TimeKey && attr.Value.Kind() == slog.KindTime {
		return slog.Time(attr.Key, attr.Value.Time().UTC().Round(time.Millisecond))
	}
	key := strings.ToLower(strings.ReplaceAll(attr.Key, "-", "_"))
	switch key {
	case "password", "password_hash", "authorization", "api_key", "token", "access_token", "refresh_token", "secret", "cookie", "set_cookie", "database_url", "dsn":
		return slog.String(attr.Key, "[REDACTED]")
	}
	return attr
}

// developmentHandler keeps redaction and timestamps consistent across formats.
func developmentHandler(out io.Writer, level slog.Level, color bool) slog.Handler {
	return tint.NewTextHandler(out, &tint.Options{Level: level, ReplaceAttr: redact, TimeFormat: time.RFC3339Nano, NoColor: !color})
}

func supportsColor(out io.Writer) bool {
	file, ok := out.(*os.File)
	return ok && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && term.IsTerminal(int(file.Fd()))
}
