package app

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/vivek-344/diagon/services/gateway/internal/client"
	"github.com/vivek-344/diagon/services/gateway/internal/config"
	"github.com/vivek-344/diagon/services/gateway/internal/handler"
	"github.com/vivek-344/diagon/services/gateway/internal/metrics"
	"github.com/vivek-344/diagon/services/gateway/internal/middleware"
	"github.com/vivek-344/diagon/services/gateway/internal/server"
	"google.golang.org/grpc"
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
	dialOptions := []grpc.DialOption{
		client.WithLogging(logger),
	}

	if cfg.Auth.TLSCAFile != "" {
		tlsOption, err := client.WithTLS(cfg.Auth.TLSCAFile)
		if err != nil {
			return nil, err
		}

		dialOptions = append(dialOptions, tlsOption)
	} else {
		logger.Warn("tls to auth service is disabled")
	}

	authClient, err := client.NewAuthClient(
		cfg.Auth.GRPCAddress,
		dialOptions...,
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

	if cfg.App.TLSCertFile != "" {
		certificate, err := tls.LoadX509KeyPair(
			cfg.App.TLSCertFile,
			cfg.App.TLSKeyFile,
		)
		if err != nil {
			authClient.Close()
			return nil, fmt.Errorf("app: load http tls certificate: %w", err)
		}

		httpServer.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{certificate},
			MinVersion:   tls.VersionTLS12,
		}
	} else {
		logger.Warn("http tls is disabled")
	}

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
