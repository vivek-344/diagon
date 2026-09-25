package app

import (
	"database/sql"
	"log/slog"

	"github.com/redis/go-redis/v9"
	"github.com/vivek-344/diagon/services/auth/internal/config"
	"github.com/vivek-344/diagon/services/auth/internal/handler"
	"github.com/vivek-344/diagon/services/auth/internal/repository"
	"github.com/vivek-344/diagon/services/auth/internal/security"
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

	return &App{
		cfg:    cfg,
		logger: logger,
		db:     db,
		redis:  redis,

		userRepository:         userRepository,
		refreshTokenRepository: refreshTokenRepository,
		authService:            authService,
		authHandler:            authHandler,
	}
}
