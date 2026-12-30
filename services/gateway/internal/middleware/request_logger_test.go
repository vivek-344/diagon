package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestRequestLogger(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus string
	}{
		{
			name: "explicit status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
			},
			wantStatus: "201",
		},
		{
			name: "implicit status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("ok"))
			},
			wantStatus: "200",
		},
		{
			name:       "no response",
			handler:    func(w http.ResponseWriter, r *http.Request) {},
			wantStatus: "200",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&output, nil))

			next := http.HandlerFunc(tt.handler)

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req = req.WithContext(
				context.WithValue(
					req.Context(),
					requestIDContextKey{},
					"request-123",
				),
			)

			rec := httptest.NewRecorder()

			RequestLogger(logger)(next).ServeHTTP(rec, req)

			log := output.String()

			for _, expected := range []string{
				"http request",
				"GET",
				"/test",
				tt.wantStatus,
				"request-123",
			} {
				if !strings.Contains(log, expected) {
					t.Errorf("log does not contain %q: %s", expected, log)
				}
			}
		})
	}
}

func TestStatusRecorder_WriteHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	w := &statusRecorder{ResponseWriter: rec}

	w.WriteHeader(http.StatusCreated)

	if w.status != http.StatusCreated {
		t.Fatalf("status = %d", w.status)
	}
}

func TestStatusRecorder_Write(t *testing.T) {
	rec := httptest.NewRecorder()
	w := &statusRecorder{ResponseWriter: rec}

	n, err := w.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}

	if n != 5 {
		t.Fatalf("written bytes = %d", n)
	}

	if w.status != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.status)
	}
}

func TestRequestLogger_IncludesTraceID(t *testing.T) {
	var output bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&output, nil),
	)

	traceID, err := trace.TraceIDFromHex(
		"0123456789abcdef0123456789abcdef",
	)
	if err != nil {
		t.Fatal(err)
	}

	spanID, err := trace.SpanIDFromHex(
		"0123456789abcdef",
	)
	if err != nil {
		t.Fatal(err)
	}

	spanContext := trace.NewSpanContext(
		trace.SpanContextConfig{
			TraceID:    traceID,
			SpanID:     spanID,
			TraceFlags: trace.FlagsSampled,
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/health/live",
		nil,
	)

	req = req.WithContext(
		trace.ContextWithSpanContext(
			req.Context(),
			spanContext,
		),
	)

	rec := httptest.NewRecorder()

	RequestLogger(logger)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	).ServeHTTP(rec, req)

	logOutput := output.String()

	if !strings.Contains(logOutput, traceID.String()) {
		t.Fatalf(
			"expected log to contain trace ID %q, got %s",
			traceID.String(),
			logOutput,
		)
	}
}
