package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/vivek-344/diagon/services/auth/internal/domain"
	"github.com/vivek-344/diagon/services/auth/internal/repository"
	"github.com/vivek-344/diagon/services/auth/internal/security"
)

type AuthService struct {
	users         UserRepository
	tokens        TokenManager
	refreshTokens RefreshTokenRepository
}

func NewAuthService(
	users UserRepository,
	tokens TokenManager,
	refreshTokens RefreshTokenRepository,
) *AuthService {
	return &AuthService{
		users:         users,
		tokens:        tokens,
		refreshTokens: refreshTokens,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	email string,
	password string,
) (*domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if !isValidEmail(email) {
		return nil, ErrInvalidEmail
	}

	if len(password) < 8 {
		return nil, ErrInvalidPassword
	}

	passwordHash, err := security.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("service: hash password: %w", err)
	}

	user, err := s.users.Create(
		ctx,
		email,
		passwordHash,
	)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return nil, ErrEmailExists
		}

		return nil, fmt.Errorf("service: create user: %w", err)
	}

	return user, nil
}

// isValidEmail accepts a bare address only, without a display name.
func isValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)

	return err == nil && address.Address == email
}

func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
) (*domain.User, *security.TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if email == "" || !strings.Contains(email, "@") {
		return nil, nil, ErrInvalidCredentials
	}

	if password == "" {
		return nil, nil, ErrInvalidCredentials
	}

	user, err := s.users.FindByEmail(
		ctx,
		email,
	)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, nil, ErrInvalidCredentials
		}

		return nil, nil, fmt.Errorf(
			"service: find user: %w",
			err,
		)
	}

	ok, err := security.VerifyPassword(
		password,
		user.PasswordHash,
	)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"service: verify password: %w",
			err,
		)
	}

	if !ok {
		return nil, nil, ErrInvalidCredentials
	}

	tokens, err := s.tokens.GenerateTokenPair(
		user.ID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"service: generate tokens: %w",
			err,
		)
	}

	if err := s.refreshTokens.Store(
		ctx,
		tokens.RefreshJTI,
		user.ID,
		tokens.RefreshExpiresIn,
	); err != nil {
		return nil, nil, fmt.Errorf(
			"service: store refresh token: %w",
			err,
		)
	}

	return user, tokens, nil
}

func (s *AuthService) Refresh(
	ctx context.Context,
	refreshToken string,
) (*security.TokenPair, error) {
	userID, jti, err := s.tokens.ValidateRefreshToken(
		refreshToken,
	)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	tokens, err := s.tokens.GenerateTokenPair(userID)
	if err != nil {
		return nil, fmt.Errorf(
			"service: generate refreshed tokens: %w",
			err,
		)
	}

	if err := s.refreshTokens.Rotate(
		ctx,
		jti,
		tokens.RefreshJTI,
		userID,
		tokens.RefreshExpiresIn,
	); err != nil {
		if errors.Is(err, repository.ErrRefreshTokenReused) {
			return nil, ErrRefreshTokenReused
		}

		if errors.Is(err, repository.ErrRefreshTokenNotFound) ||
			errors.Is(err, repository.ErrRefreshTokenUserMismatch) {
			return nil, ErrInvalidRefreshToken
		}

		return nil, fmt.Errorf(
			"service: rotate refresh token: %w",
			err,
		)
	}

	return tokens, nil
}

// Logout revokes the refresh-token family associated with the supplied token.
// userID must come from the authenticated access token, not the request body.
func (s *AuthService) Logout(
	ctx context.Context,
	userID string,
	refreshToken string,
) error {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(refreshToken) == "" {
		return ErrInvalidRefreshToken
	}

	tokenUserID, jti, err := s.tokens.ValidateRefreshToken(refreshToken)
	if err != nil || tokenUserID != userID || jti == "" {
		return ErrInvalidRefreshToken
	}

	if err := s.refreshTokens.RevokeFamily(ctx, jti, userID); err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) ||
			errors.Is(err, repository.ErrRefreshTokenUserMismatch) {
			return ErrInvalidRefreshToken
		}
		return fmt.Errorf("service: revoke refresh token family: %w", err)
	}

	return nil
}

func (s *AuthService) ValidateAccessToken(
	accessToken string,
) (string, error) {
	userID, err := s.tokens.ValidateAccessToken(
		accessToken,
	)
	if err != nil {
		return "", ErrInvalidAccessToken
	}

	return userID, nil
}

func (s *AuthService) GetUser(
	ctx context.Context,
	userID string,
) (*domain.User, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrUserNotFound
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		return nil, fmt.Errorf(
			"service: find user by id: %w",
			err,
		)
	}

	return user, nil
}
