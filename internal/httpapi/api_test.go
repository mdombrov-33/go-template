package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/go-template/internal/store"
)

type unavailable struct{ Repository }

func (unavailable) Ping(context.Context) error { return fmt.Errorf("unavailable") }
func TestHealthAndCORS(t *testing.T) {
	h := New(unavailable{}, slog.New(slog.NewTextHandler(io.Discard, nil)), time.Hour, []string{"http://localhost:3000"})
	for _, tc := range []struct {
		method, path, origin string
		want                 int
	}{{"GET", "/health/live", "", 200}, {"GET", "/health/ready", "", 503}, {"GET", "/missing", "", 404}, {"OPTIONS", "/v1/projects", "http://localhost:3000", 204}, {"OPTIONS", "/v1/projects", "https://evil.example", 403}, {"GET", "/v1/me", "", 401}} {
		t.Run(tc.path+tc.origin, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
				req.Header.Set("Access-Control-Request-Method", "GET")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("got %d: %s", w.Code, w.Body.String())
			}
			if tc.origin == "http://localhost:3000" && w.Header().Get("Access-Control-Allow-Origin") != tc.origin {
				t.Fatal("missing CORS header")
			}
		})
	}
}
func TestIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := store.Open(ctx, dsn, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	h := New(db, slog.New(slog.NewTextHandler(io.Discard, nil)), time.Hour, nil)
	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
	other := "other-" + email
	t.Cleanup(func() {
		_, err := db.DB.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, []string{email, other})
		if err != nil {
			t.Error(err)
		}
	})
	call := func(method, path, body, token string) (int, map[string]json.RawMessage) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var out map[string]json.RawMessage
		if w.Body.Len() > 0 && json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatalf("invalid response: %s", w.Body)
		}
		return w.Code, out
	}
	expect := func(got, want int) {
		t.Helper()
		if got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	}
	register := func(e string) {
		status, _ := call("POST", "/v1/users", fmt.Sprintf(`{"email":%q,"password":"correct horse battery"}`, e), "")
		expect(status, 201)
	}
	login := func(e string) string {
		status, out := call("POST", "/v1/tokens", fmt.Sprintf(`{"email":%q,"password":"correct horse battery"}`, e), "")
		expect(status, 201)
		var token string
		if err := json.Unmarshal(out["token"], &token); err != nil {
			t.Fatal(err)
		}
		return token
	}
	register(email)
	register(other)
	token := login(email)
	otherToken := login(other)
	status, _ := call("POST", "/v1/users", fmt.Sprintf(`{"email":%q,"password":"correct horse battery"}`, strings.ToUpper(email)), "")
	expect(status, 409)
	status, _ = call("POST", "/v1/tokens", fmt.Sprintf(`{"email":%q,"password":"wrong password"}`, email), "")
	expect(status, 401)
	status, _ = call("POST", "/v1/projects", `{"name":"x","extra":true}`, token)
	expect(status, 400)
	status, out := call("POST", "/v1/projects", `{"name":"example"}`, token)
	expect(status, 201)
	var p store.Project
	if err := json.Unmarshal(out["project"], &p); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/v1/projects/%d", p.ID)
	status, _ = call("GET", path, "", otherToken)
	expect(status, 404)
	status, _ = call("PUT", path, `{"name":"stolen"}`, otherToken)
	expect(status, 404)
	status, _ = call("DELETE", path, "", otherToken)
	expect(status, 404)
	status, _ = call("PUT", path, `{"name":"renamed"}`, token)
	expect(status, 200)
	status, out = call("GET", "/v1/projects?limit=1", "", token)
	expect(status, 200)
	if !bytes.Contains(out["projects"], []byte("renamed")) {
		t.Fatal("missing project")
	}
	status, _ = call("DELETE", path, "", token)
	expect(status, 204)
	status, _ = call("GET", path, "", token)
	expect(status, 404)
	status, _ = call("DELETE", "/v1/tokens/current", "", token)
	expect(status, 204)
	status, _ = call("GET", "/v1/me", "", token)
	expect(status, 401)
}
