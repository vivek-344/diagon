package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/vivek-344/diagon/services/gateway/internal/handler"
	"github.com/vivek-344/diagon/services/gateway/internal/metrics"
	"github.com/vivek-344/diagon/services/gateway/internal/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func NewHTTPServer(
	port int,
	logger *slog.Logger,
	appMetrics *metrics.Metrics,
	authHandler *handler.AuthHandler,
	authMiddleware *middleware.AuthMiddleware,
	checkReady func(context.Context) error,
) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"POST /api/v1/auth/register",
		authHandler.Register,
	)

	mux.HandleFunc(
		"POST /api/v1/auth/login",
		authHandler.Login,
	)

	mux.HandleFunc(
		"POST /api/v1/auth/refresh",
		authHandler.Refresh,
	)

	mux.HandleFunc(
		"GET /health/live",
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	)

	mux.HandleFunc(
		"GET /health/ready",
		func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(
				r.Context(),
				2*time.Second,
			)
			defer cancel()

			if checkReady == nil || checkReady(ctx) != nil {
				http.Error(
					w,
					"service not ready",
					http.StatusServiceUnavailable,
				)
				return
			}

			w.WriteHeader(http.StatusOK)
		},
	)

	mux.Handle(
		"GET /api/v1/auth/me",
		authMiddleware.RequireAuth(
			http.HandlerFunc(authHandler.GetCurrentUser),
		),
	)

	handler := middleware.RequestID(
		middleware.RequestLogger(logger)(
			middleware.Metrics(appMetrics)(
				mux,
			),
		),
	)

	handler = otelhttp.NewHandler(
		handler,
		"gateway",
	)

	return &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}
