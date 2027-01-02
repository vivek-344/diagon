package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	authv1 "github.com/vivek-344/diagon/gen/auth/v1"
	"github.com/vivek-344/diagon/services/gateway/internal/handler"
	"github.com/vivek-344/diagon/services/gateway/internal/metrics"
	"github.com/vivek-344/diagon/services/gateway/internal/middleware"
)

type fakeAuthClient struct{}

func (f *fakeAuthClient) Register(
	context.Context,
	string,
	string,
) (*authv1.RegisterResponse, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeAuthClient) Login(
	context.Context,
	string,
	string,
) (*authv1.LoginResponse, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeAuthClient) Refresh(
	context.Context,
	string,
) (*authv1.RefreshResponse, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeAuthClient) Logout(context.Context, string, string) (*authv1.LogoutResponse, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeAuthClient) ValidateAccessToken(
	context.Context,
	string,
) (*authv1.ValidateAccessTokenResponse, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeAuthClient) GetUser(
	context.Context,
	string,
) (*authv1.GetUserResponse, error) {
	return nil, errors.New("not implemented")
}

func newTestHTTPServer(
	checkReady func(context.Context) error,
) *http.Server {
	authClient := &fakeAuthClient{}
	registry := prometheus.NewRegistry()
	appMetrics := metrics.New()

	if err := appMetrics.Register(registry); err != nil {
		panic(err)
	}

	authHandler := handler.NewAuthHandler(authClient)
	authMiddleware := middleware.NewAuthMiddleware(authClient)

	return NewHTTPServer(
		8080,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		appMetrics,
		authHandler,
		authMiddleware,
		checkReady,
	)
}

func TestHTTPServer_HealthLive(t *testing.T) {
	srv := newTestHTTPServer(func(context.Context) error {
		return nil
	})

	req := httptest.NewRequest(
		http.MethodGet,
		"/health/live",
		nil,
	)

	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestHTTPServer_HealthReady(t *testing.T) {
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
			name: "auth unavailable",
			checkReady: func(context.Context) error {
				return errors.New("auth unavailable")
			},
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "missing readiness check",
			checkReady: nil,
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestHTTPServer(tt.checkReady)

			req := httptest.NewRequest(
				http.MethodGet,
				"/health/ready",
				nil,
			)

			rec := httptest.NewRecorder()
			srv.Handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"expected %d, got %d",
					tt.wantStatus,
					rec.Code,
				)
			}
		})
	}
}

func TestHTTPServer_ProtectedRoutesRequireAuthentication(t *testing.T) {
	srv := newTestHTTPServer(func(context.Context) error {
		return nil
	})

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "current user", method: http.MethodGet, path: "/api/v1/auth/me"},
		{name: "logout", method: http.MethodPost, path: "/api/v1/auth/logout"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{"refresh_token":"refresh-token"}`))
			rec := httptest.NewRecorder()
			srv.Handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d", rec.Code)
			}
		})
	}
}

func TestMetricsServer_ServesMetrics(t *testing.T) {
	registry := prometheus.NewRegistry()

	appMetrics := metrics.New()
	if err := appMetrics.Register(registry); err != nil {
		t.Fatal(err)
	}

	appMetrics.ObserveHTTP(
		http.MethodGet,
		"/health/live",
		http.StatusOK,
		10,
	)

	srv := NewMetricsServer(9090, registry)

	req := httptest.NewRequest(
		http.MethodGet,
		"/metrics",
		nil,
	)

	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "http_requests_total") {
		t.Fatal("expected Prometheus metrics in response")
	}
}
