package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/vivek-344/diagon/services/auth/internal/domain"
	"github.com/vivek-344/diagon/services/auth/internal/security"
)

func TestAuthService_Login_InvalidStoredPasswordHash(t *testing.T) {
	repo := &mockUserRepository{
		findByEmailFn: func(
			context.Context,
			string,
		) (*domain.User, error) {
			return &domain.User{
				ID:           "user-123",
				Email:        "user@example.com",
				PasswordHash: "invalid-hash",
			}, nil
		},
	}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	_, _, err := svc.Login(
		context.Background(),
		"user@example.com",
		"password",
	)

	if err == nil {
		t.Fatal("expected password verification error")
	}

	if !strings.Contains(err.Error(), "verify password") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAuthService_Refresh_TokenGenerationError(t *testing.T) {
	generationError := errors.New("token generation failed")

	tokenManager := &mockTokenManager{
		validateRefreshTokenFn: func(string) (string, string, error) {
			return "user-123", "old-jti", nil
		},
		generateTokenPairFn: func(string) (*security.TokenPair, error) {
			return nil, generationError
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		&mockRefreshTokenRepository{},
	)

	_, err := svc.Refresh(
		context.Background(),
		"valid-refresh-token",
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "generate refreshed tokens") {
		t.Fatalf("unexpected error: %v", err)
	}

	if !errors.Is(err, generationError) {
		t.Fatalf("expected wrapped generation error, got %v", err)
	}
}

func TestAuthService_GetUser_RepositoryError(t *testing.T) {
	repositoryError := errors.New("database unavailable")

	repo := &mockUserRepository{
		findByIDFn: func(
			context.Context,
			string,
		) (*domain.User, error) {
			return nil, repositoryError
		},
	}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	_, err := svc.GetUser(
		context.Background(),
		"user-123",
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "find user by id") {
		t.Fatalf("unexpected error: %v", err)
	}

	if !errors.Is(err, repositoryError) {
		t.Fatalf("expected wrapped repository error, got %v", err)
	}
}
