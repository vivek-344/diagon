package app

import (
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/vivek-344/diagon/services/gateway/internal/client"
	"github.com/vivek-344/diagon/services/gateway/internal/config"
	"github.com/vivek-344/diagon/services/gateway/internal/handler"
	"github.com/vivek-344/diagon/services/gateway/internal/metrics"
	"github.com/vivek-344/diagon/services/gateway/internal/middleware"
	"github.com/vivek-344/diagon/services/gateway/internal/server"
)

type App struct {
	cfg    *config.Config
	logger *slog.Logger

	authClient     *client.AuthClient
	authMiddleware *middleware.AuthMiddleware
	authHandler    *handler.AuthHandler
	httpServer     *http.Server

	metrics  *metrics.Metrics
	registry *prometheus.Registry

	metricsServer *http.Server
}

func New(
	cfg *config.Config,
	logger *slog.Logger,
) (*App, error) {
	authClient, err := client.NewAuthClient(
		cfg.Auth.GRPCAddress,
	)
	if err != nil {
		return nil, err
	}

	registry := prometheus.NewRegistry()

	registry.MustRegister(
		prometheus.NewGoCollector(),
		prometheus.NewProcessCollector(
			prometheus.ProcessCollectorOpts{},
		),
	)

	appMetrics := metrics.New()

	if err := appMetrics.Register(registry); err != nil {
		authClient.Close()
		return nil, err
	}

	authMiddleware := middleware.NewAuthMiddleware(
		authClient,
	)

	authHandler := handler.NewAuthHandler(
		authClient,
	)

	httpServer := server.NewHTTPServer(
		cfg.App.HTTPPort,
		logger,
		appMetrics,
		authHandler,
		authMiddleware,
		authClient.CheckReady,
	)

	metricsServer := server.NewMetricsServer(
		cfg.App.MetricsPort,
		registry,
	)

	return &App{
		cfg:            cfg,
		logger:         logger,
		authClient:     authClient,
		authMiddleware: authMiddleware,
		authHandler:    authHandler,
		httpServer:     httpServer,
		metrics:        appMetrics,
		registry:       registry,
		metricsServer:  metricsServer,
	}, nil
}

func (a *App) Close() error {
	return a.authClient.Close()
}
