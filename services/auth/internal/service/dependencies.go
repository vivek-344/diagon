package service

import (
	"context"
	"time"

	"github.com/vivek-344/diagon/services/auth/internal/domain"
	"github.com/vivek-344/diagon/services/auth/internal/security"
)

type UserRepository interface {
	Create(
		ctx context.Context,
		email string,
		passwordHash string,
	) (*domain.User, error)

	FindByEmail(
		ctx context.Context,
		email string,
	) (*domain.User, error)

	FindByID(
		ctx context.Context,
		id string,
	) (*domain.User, error)
}

type TokenManager interface {
	GenerateTokenPair(userID string) (*security.TokenPair, error)

	ValidateAccessToken(accessToken string) (string, error)

	ValidateRefreshToken(refreshToken string) (userID string, jti string, err error)
}

type RefreshTokenRepository interface {
	Store(
		ctx context.Context,
		jti string,
		userID string,
		ttl time.Duration,
	) error

	Get(
		ctx context.Context,
		jti string,
	) (string, error)

	Delete(
		ctx context.Context,
		jti string,
	) error

	Rotate(
		ctx context.Context,
		oldJTI string,
		newJTI string,
		userID string,
		ttl time.Duration,
	) error

	RevokeFamily(
		ctx context.Context,
		jti string,
		userID string,
	) error
}
