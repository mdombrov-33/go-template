package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/go-template/internal/store"
)

type loggingRepo struct{ Repository }

func (loggingRepo) UserByToken(context.Context, string) (store.User, error) {
	return store.User{ID: 42}, nil
}
func (loggingRepo) GetProject(context.Context, int64, int64) (store.Project, error) {
	return store.Project{}, errors.New("sensitive error value")
}

func TestRequestLogging(t *testing.T) {
	var out bytes.Buffer
	handler := New(loggingRepo{}, slog.New(slog.NewJSONHandler(&out, nil)), time.Hour, nil)
	token := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	req := httptest.NewRequest(http.MethodGet, "/v1/projects/5?secret=do-not-log", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "request-123")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != 500 || w.Header().Get("X-Request-ID") != "request-123" {
		t.Fatalf("status %d headers %v", w.Code, w.Header())
	}
	if strings.Count(out.String(), "\n") != 1 || strings.Contains(out.String(), token) || strings.Contains(out.String(), "sensitive error value") || strings.Contains(out.String(), "do-not-log") {
		t.Fatal(out.String())
	}
	var record map[string]any
	if err := json.Unmarshal(out.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	if record["level"] != "ERROR" || record["request_id"] != "request-123" || record["user_id"] != float64(42) || record["route"] != "/v1/projects/{id}" || record["stack_trace"] == nil {
		t.Fatal(record)
	}
}

func TestRequestIDValidation(t *testing.T) {
	if got := requestID("safe-123_test"); got != "safe-123_test" {
		t.Fatal(got)
	}
	for _, bad := range []string{"bad id", strings.Repeat("a", 129), ""} {
		if got := requestID(bad); len(got) != 32 || got == bad {
			t.Fatal(got)
		}
	}
}

type panicRepo struct{ Repository }

func (panicRepo) Ping(context.Context) error { panic("secret panic value") }

func TestPanicProducesOneErrorLog(t *testing.T) {
	var out bytes.Buffer
	handler := New(panicRepo{}, slog.New(slog.NewJSONHandler(&out, nil)), time.Hour, nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if w.Code != 500 || strings.Count(out.String(), "\n") != 1 || strings.Contains(out.String(), "secret panic value") {
		t.Fatal(w.Code, out.String())
	}
	var record map[string]any
	if err := json.Unmarshal(out.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	if record["level"] != "ERROR" || record["panic"] != true || record["stack_trace"] == nil {
		t.Fatal(record)
	}
}
