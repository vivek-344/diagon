package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestHealthServer_Liveness(t *testing.T) {
	server := NewHealthServer(
		9090,
		prometheus.NewRegistry(),
		func(context.Context) error {
			return errors.New("dependencies unavailable")
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/health/live",
		nil,
	)
	rec := httptest.NewRecorder()

	server.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}
}

func TestHealthServer_Readiness(t *testing.T) {
	tests := []struct {
		name       string
		checkReady func(context.Context) error
		wantStatus int
	}{
		{
			name: "ready",
			checkReady: func(context.Context) error {
				return nil
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "not ready",
			checkReady: func(context.Context) error {
				return errors.New("database unavailable")
			},
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := NewHealthServer(
				9090,
				prometheus.NewRegistry(),
				tt.checkReady,
			)

			req := httptest.NewRequest(
				http.MethodGet,
				"/health/ready",
				nil,
			)
			rec := httptest.NewRecorder()

			server.Handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"expected status %d, got %d",
					tt.wantStatus,
					rec.Code,
				)
			}

			if tt.wantStatus == http.StatusServiceUnavailable &&
				!strings.Contains(rec.Body.String(), "not ready") {
				t.Fatalf(
					"expected not ready response, got %q",
					rec.Body.String(),
				)
			}
		})
	}
}

func TestHealthServer_ReadinessUsesRequestContext(t *testing.T) {
	called := false

	server := NewHealthServer(
		9090,
		prometheus.NewRegistry(),
		func(ctx context.Context) error {
			called = true

			if _, ok := ctx.Deadline(); !ok {
				t.Error("expected readiness check to have a deadline")
			}

			return nil
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/health/ready",
		nil,
	)
	rec := httptest.NewRecorder()

	server.Handler.ServeHTTP(rec, req)

	if !called {
		t.Fatal("expected readiness check to be called")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}
}

func TestHealthServer_Metrics(t *testing.T) {
	registry := prometheus.NewRegistry()

	testGauge := prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "diagon_test_metric",
			Help: "Metric used by the health server test.",
		},
	)
	testGauge.Set(42)

	if err := registry.Register(testGauge); err != nil {
		t.Fatalf("register test metric: %v", err)
	}

	server := NewHealthServer(
		9090,
		registry,
		func(context.Context) error {
			return nil
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/metrics",
		nil,
	)
	rec := httptest.NewRecorder()

	server.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}

	if !strings.Contains(
		rec.Body.String(),
		"diagon_test_metric 42",
	) {
		t.Fatalf(
			"expected test metric in response, got %q",
			rec.Body.String(),
		)
	}
}
