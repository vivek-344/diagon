package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	appmetrics "github.com/vivek-344/diagon/services/gateway/internal/metrics"
)

func TestMetricsMiddleware(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		status  int
		route   string
	}{
		{
			name: "explicit status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
			},
			status: http.StatusCreated,
			route:  "POST /users",
		},
		{
			name: "implicit status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("ok"))
			},
			status: http.StatusOK,
			route:  "GET /health",
		},
		{
			name: "unmatched route",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			status: http.StatusNotFound,
			route:  "unmatched",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := appmetrics.New()
			registry := prometheus.NewRegistry()

			if err := m.Register(registry); err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Pattern = tt.route

			rec := httptest.NewRecorder()

			Metrics(m)(tt.handler).ServeHTTP(rec, req)

			got := testutil.ToFloat64(
				m.HTTPRequestsTotal.WithLabelValues(
					req.Method,
					tt.route,
					strconv.Itoa(tt.status),
				),
			)

			if got != 1 {
				t.Fatalf("request counter = %v, want 1", got)
			}

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}
