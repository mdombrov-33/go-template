package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestFormatsLevelsAndRedaction(t *testing.T) {
	var out bytes.Buffer
	log := New(&out, "production", "info", "service", "v1", "abc", "host")
	log.Debug("hidden")
	log.Info("event", "token", "secret-value", "password", "secret-value", "ok", "visible")
	if strings.Contains(out.String(), "secret-value") || strings.Contains(out.String(), "hidden") {
		t.Fatal(out.String())
	}
	var record map[string]any
	if err := json.Unmarshal(out.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	if record["msg"] != "event" || record["token"] != "[REDACTED]" || record["service"] != "service" || record["git_sha"] != "abc" {
		t.Fatal(record)
	}
	out.Reset()
	New(&out, "development", "debug", "service", "dev", "unknown", "host").Debug("diagnostic")
	if !strings.Contains(out.String(), "diagnostic") || strings.HasPrefix(out.String(), "{") {
		t.Fatal(out.String())
	}
}

func TestDevelopmentColorAndRedaction(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(developmentHandler(&out, slog.LevelInfo, true))
	logger.Info("event", "token", "secret-value")
	if !strings.Contains(out.String(), "\x1b[") || strings.Contains(out.String(), "secret-value") || !strings.Contains(out.String(), "[REDACTED]") {
		t.Fatal(out.String())
	}
	out.Reset()
	logger = slog.New(developmentHandler(&out, slog.LevelInfo, false))
	logger.Info("event")
	if strings.Contains(out.String(), "\x1b[") {
		t.Fatal(out.String())
	}
}
