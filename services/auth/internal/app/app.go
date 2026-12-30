package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"github.com/vivek-344/diagon/services/auth/internal/config"
	"github.com/vivek-344/diagon/services/auth/internal/handler"
	"github.com/vivek-344/diagon/services/auth/internal/repository"
	"github.com/vivek-344/diagon/services/auth/internal/security"
	"github.com/vivek-344/diagon/services/auth/internal/server"
	"github.com/vivek-344/diagon/services/auth/internal/service"
)

type App struct {
	cfg    *config.Config
	logger *slog.Logger
	db     *sql.DB
	redis  *redis.Client

	userRepository         *repository.UserRepository
	refreshTokenRepository *repository.RefreshTokenRepository
	authService            *service.AuthService
	authHandler            *handler.AuthHandler

	registry     *prometheus.Registry
	healthServer *http.Server

	readiness *server.Readiness
}

func New(
	cfg *config.Config,
	logger *slog.Logger,
	db *sql.DB,
	redis *redis.Client,
) *App {
	userRepository := repository.NewUserRepository(db)

	tokenManager := security.NewTokenManager(
		cfg.JWT.SigningKey,
		cfg.JWT.AccessDuration,
		cfg.JWT.RefreshDuration,
	)

	refreshTokenRepository := repository.NewRefreshTokenRepository(redis)

	authService := service.NewAuthService(
		userRepository,
		tokenManager,
		refreshTokenRepository,
	)

	authHandler := handler.NewAuthHandler(
		authService,
		logger,
	)

	registry := prometheus.NewRegistry()

	registry.MustRegister(
		prometheus.NewGoCollector(),
		prometheus.NewProcessCollector(
			prometheus.ProcessCollectorOpts{},
		),
	)

	a := &App{
		cfg:    cfg,
		logger: logger,
		db:     db,
		redis:  redis,

		userRepository:         userRepository,
		refreshTokenRepository: refreshTokenRepository,
		authService:            authService,
		authHandler:            authHandler,

		registry: registry,
	}

	a.healthServer = server.NewHealthServer(
		cfg.App.MetricsPort,
		registry,
		a.CheckMonitoredReady,
	)

	return a
}

func (a *App) CheckReady(ctx context.Context) error {
	if err := a.db.PingContext(ctx); err != nil {
		return fmt.Errorf(
			"postgres: %w",
			err,
		)
	}

	if err := a.redis.Ping(ctx).Err(); err != nil {
		return fmt.Errorf(
			"redis: %w",
			err,
		)
	}

	return nil
}

func (a *App) CheckMonitoredReady(
	ctx context.Context,
) error {
	if a.readiness == nil {
		return fmt.Errorf("readiness monitor is not initialized")
	}

	return a.readiness.CheckReady(ctx)
}
