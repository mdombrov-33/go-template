package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"errors"
	"example.com/go-template/internal/logging"
	"example.com/go-template/internal/observability"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type requestState struct {
	id       string
	userID   int64
	err      error
	stack    string
	panicked bool
}
type requestStateKey struct{}

func state(r *http.Request) *requestState {
	s, _ := r.Context().Value(requestStateKey{}).(*requestState)
	return s
}

type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *responseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *responseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *responseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytes += n
	return n, err
}

func requestID(in string) string {
	if len(in) > 0 && len(in) <= 128 && strings.Trim(in, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_") == "" {
		return in
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "unavailable"
	}
	return hex.EncodeToString(id[:])
}

func (a *API) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		s := &requestState{id: requestID(r.Header.Get("X-Request-ID"))}
		ctx := context.WithValue(r.Context(), requestStateKey{}, s)
		ctx = observability.WithRequestID(ctx, s.id)
		logger := a.log.With("request_id", s.id)
		spanContext := trace.SpanContextFromContext(ctx)
		if spanContext.IsValid() {
			logger = logger.With("trace_id", spanContext.TraceID().String(), "span_id", spanContext.SpanID().String())
		}
		r = r.WithContext(logging.WithContext(ctx, logger))
		w.Header().Set("X-Request-ID", s.id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		rw := &responseWriter{ResponseWriter: w}
		defer func() {
			if recover() != nil {
				s.panicked = true
				s.stack = string(debug.Stack())
				if rw.status == 0 {
					fail(rw, http.StatusInternalServerError, "internal server error")
				}
			}
			if rw.status == 0 {
				rw.status = http.StatusOK
			}
			route := chi.RouteContext(r.Context()).RoutePattern()
			if route == "" {
				route = "unmatched"
			}
			if a.metrics != nil {
				a.metrics.Observe(r.Method, route, rw.status, time.Since(start).Seconds())
			}
			span := trace.SpanFromContext(r.Context())
			span.SetName(r.Method + " " + route)
			span.SetAttributes(attribute.String("http.route", route))
			attrs := []any{"method", r.Method, "route", route, "status", rw.status, "duration_ms", float64(time.Since(start).Microseconds()) / 1000, "response_body_bytes", rw.bytes}
			if r.ContentLength >= 0 {
				attrs = append(attrs, "request_content_length", r.ContentLength)
			}
			if s.userID != 0 {
				attrs = append(attrs, "user_id", s.userID)
			}
			if s.err != nil {
				// Error strings from drivers can contain credentials or user data; record the type and safe database code instead.
				attrs = append(attrs, "error_type", fmt.Sprintf("%T", s.err))
				var pgErr *pgconn.PgError
				if errors.As(s.err, &pgErr) {
					attrs = append(attrs, "db_error_code", pgErr.Code)
				}
			}
			if s.stack != "" {
				attrs = append(attrs, "stack_trace", s.stack)
			}
			if s.panicked {
				attrs = append(attrs, "panic", true)
			}
			if rw.status >= 500 || s.panicked {
				logger.ErrorContext(r.Context(), "request_served", attrs...)
			} else {
				logger.InfoContext(r.Context(), "request_served", attrs...)
			}
		}()
		origin := r.Header.Get("Origin")
		if origin != "" {
			rw.Header().Add("Vary", "Origin")
			if a.origins[origin] {
				rw.Header().Set("Access-Control-Allow-Origin", origin)
				if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
					rw.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
					rw.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
					rw.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
					rw.Header().Set("Access-Control-Max-Age", "600")
					rw.WriteHeader(http.StatusNoContent)
					return
				}
				rw.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
			} else if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				fail(rw, http.StatusForbidden, "origin not allowed")
				return
			}
		}
		next.ServeHTTP(rw, r)
	})
}
