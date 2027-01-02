package service

import (
	"context"
	"time"

	"github.com/vivek-344/diagon/services/auth/internal/domain"
	"github.com/vivek-344/diagon/services/auth/internal/security"
)

type mockUserRepository struct {
	createFn      func(context.Context, string, string) (*domain.User, error)
	findByEmailFn func(context.Context, string) (*domain.User, error)
	findByIDFn    func(context.Context, string) (*domain.User, error)
}

func (m *mockUserRepository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
) (*domain.User, error) {
	if m.createFn == nil {
		panic("mockUserRepository.Create called without createFn")
	}

	return m.createFn(ctx, email, passwordHash)
}

func (m *mockUserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	if m.findByEmailFn == nil {
		panic("mockUserRepository.FindByEmail called without findByEmailFn")
	}

	return m.findByEmailFn(ctx, email)
}

func (m *mockUserRepository) FindByID(
	ctx context.Context,
	id string,
) (*domain.User, error) {
	if m.findByIDFn == nil {
		panic("mockUserRepository.FindByID called without findByIDFn")
	}

	return m.findByIDFn(ctx, id)
}

type mockTokenManager struct {
	generateTokenPairFn    func(string) (*security.TokenPair, error)
	validateAccessTokenFn  func(string) (string, error)
	validateRefreshTokenFn func(string) (string, string, error)
}

func (m *mockTokenManager) GenerateTokenPair(
	userID string,
) (*security.TokenPair, error) {
	return m.generateTokenPairFn(userID)
}

func (m *mockTokenManager) ValidateAccessToken(
	token string,
) (string, error) {
	return m.validateAccessTokenFn(token)
}

func (m *mockTokenManager) ValidateRefreshToken(
	token string,
) (string, string, error) {
	return m.validateRefreshTokenFn(token)
}

type mockRefreshTokenRepository struct {
	storeFn func(
		context.Context,
		string,
		string,
		time.Duration,
	) error

	getFn func(
		context.Context,
		string,
	) (string, error)

	deleteFn func(
		context.Context,
		string,
	) error

	revokeFamilyFn func(context.Context, string, string) error

	rotateFn func(
		context.Context,
		string,
		string,
		string,
		time.Duration,
	) error
}

func (m *mockRefreshTokenRepository) Store(
	ctx context.Context,
	jti string,
	userID string,
	ttl time.Duration,
) error {
	if m.storeFn == nil {
		panic("mockRefreshTokenRepository.Store called without storeFn")
	}

	return m.storeFn(ctx, jti, userID, ttl)
}

func (m *mockRefreshTokenRepository) Get(
	ctx context.Context,
	jti string,
) (string, error) {
	if m.getFn == nil {
		panic("mockRefreshTokenRepository.Get called without getFn")
	}

	return m.getFn(ctx, jti)
}

func (m *mockRefreshTokenRepository) Delete(
	ctx context.Context,
	jti string,
) error {
	if m.deleteFn == nil {
		panic("mockRefreshTokenRepository.Delete called without deleteFn")
	}

	return m.deleteFn(ctx, jti)
}

func (m *mockRefreshTokenRepository) Rotate(
	ctx context.Context,
	oldJTI string,
	newJTI string,
	userID string,
	ttl time.Duration,
) error {
	return m.rotateFn(
		ctx,
		oldJTI,
		newJTI,
		userID,
		ttl,
	)
}

func (m *mockRefreshTokenRepository) RevokeFamily(
	ctx context.Context,
	jti string,
	userID string,
) error {
	if m.revokeFamilyFn == nil {
		panic("mockRefreshTokenRepository.RevokeFamily called without revokeFamilyFn")
	}
	return m.revokeFamilyFn(ctx, jti, userID)
}
