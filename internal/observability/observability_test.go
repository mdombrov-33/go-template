package observability

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func TestMetricsAndDiagnostics(t *testing.T) {
	metrics := NewMetrics()
	metrics.Observe("GET", "/v1/projects/{id}", 500, .25)
	handler := Diagnostics(metrics, false)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/metrics", nil))
	if response.Code != 200 || !strings.Contains(response.Body.String(), `http_requests_total{method="GET",route="/v1/projects/{id}",status="500"} 1`) || !strings.Contains(response.Body.String(), "http_request_duration_seconds_bucket") {
		t.Fatalf("unexpected metrics response: %d %s", response.Code, response.Body.String())
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/debug/pprof/", nil))
	if response.Code != 404 {
		t.Fatalf("profiling should be disabled: %d", response.Code)
	}
	response = httptest.NewRecorder()
	Diagnostics(metrics, true).ServeHTTP(response, httptest.NewRequest("GET", "/debug/pprof/", nil))
	if response.Code != 200 {
		t.Fatalf("profiling should be enabled: %d", response.Code)
	}
}

func TestHTTPClientPropagatesRequestID(t *testing.T) {
	client := &http.Client{Transport: otelhttp.NewTransport(requestIDTransport{base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(r.Header.Get("X-Request-ID")))}, nil
	})})}
	request, _ := http.NewRequest("GET", "http://example.test", nil)
	request = request.WithContext(WithRequestID(request.Context(), "request-123"))
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	if string(body) != "request-123" {
		t.Fatalf("request ID = %q", body)
	}
	if request.Header.Get("X-Request-ID") != "" {
		t.Fatal("client mutated caller's request")
	}
}

func TestHTTPClientPropagatesTrace(t *testing.T) {
	previous := otel.GetTextMapPropagator()
	otel.SetTextMapPropagator(propagation.TraceContext{})
	defer otel.SetTextMapPropagator(previous)
	client := &http.Client{Transport: otelhttp.NewTransport(requestIDTransport{base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(r.Header.Get("traceparent")))}, nil
	})})}
	traceID, _ := trace.TraceIDFromHex("0123456789abcdef0123456789abcdef")
	spanID, _ := trace.SpanIDFromHex("0123456789abcdef")
	request, _ := http.NewRequest("GET", "http://example.test", nil)
	ctx := trace.ContextWithSpanContext(request.Context(), trace.NewSpanContext(trace.SpanContextConfig{TraceID: traceID, SpanID: spanID, TraceFlags: trace.FlagsSampled}))
	response, err := client.Do(request.WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	if !strings.HasPrefix(string(body), "00-0123456789abcdef0123456789abcdef-") {
		t.Fatalf("traceparent = %q", body)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
