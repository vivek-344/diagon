package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/vivek-344/diagon/services/auth/internal/domain"
	"github.com/vivek-344/diagon/services/auth/internal/repository"
	"github.com/vivek-344/diagon/services/auth/internal/security"
)

func TestAuthService_Register_InvalidEmail(t *testing.T) {
	repo := &mockUserRepository{}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	_, err := svc.Register(
		context.Background(),
		"not-an-email",
		"password123",
	)

	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf(
			"expected ErrInvalidEmail, got %v",
			err,
		)
	}
}

func TestAuthService_Register_InvalidPassword(t *testing.T) {
	repo := &mockUserRepository{}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	_, err := svc.Register(
		context.Background(),
		"user@example.com",
		"short",
	)

	if !errors.Is(err, ErrInvalidPassword) {
		t.Fatalf(
			"expected ErrInvalidPassword, got %v",
			err,
		)
	}
}

func TestAuthService_Register_Success(t *testing.T) {
	var (
		gotEmail        string
		gotPasswordHash string
	)

	repo := &mockUserRepository{
		createFn: func(
			_ context.Context,
			email string,
			passwordHash string,
		) (*domain.User, error) {
			gotEmail = email
			gotPasswordHash = passwordHash

			return &domain.User{
				ID:           "user-123",
				Email:        email,
				PasswordHash: passwordHash,
				CreatedAt:    time.Now(),
			}, nil
		},
	}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	user, err := svc.Register(
		context.Background(),
		" USER@Example.COM ",
		"password123",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotEmail != "user@example.com" {
		t.Fatalf(
			"expected normalized email, got %q",
			gotEmail,
		)
	}

	if gotPasswordHash == "" {
		t.Fatal("expected password hash")
	}

	if gotPasswordHash == "password123" {
		t.Fatal("password must not be stored in plaintext")
	}

	if user.ID != "user-123" {
		t.Fatalf(
			"expected user-123, got %s",
			user.ID,
		)
	}
}

func TestAuthService_Register_EmailExists(t *testing.T) {
	repo := &mockUserRepository{
		createFn: func(
			_ context.Context,
			_ string,
			_ string,
		) (*domain.User, error) {
			return nil, repository.ErrUserAlreadyExists
		},
	}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	_, err := svc.Register(
		context.Background(),
		"user@example.com",
		"password123",
	)

	if !errors.Is(err, ErrEmailExists) {
		t.Fatalf(
			"expected ErrEmailExists, got %v",
			err,
		)
	}
}

func TestAuthService_Register_RepositoryError(t *testing.T) {
	repo := &mockUserRepository{
		createFn: func(
			_ context.Context,
			_ string,
			_ string,
		) (*domain.User, error) {
			return nil, errors.New("database unavailable")
		},
	}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	_, err := svc.Register(
		context.Background(),
		"user@example.com",
		"password123",
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(
		err.Error(),
		"service: create user",
	) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	repo := &mockUserRepository{
		findByEmailFn: func(
			_ context.Context,
			_ string,
		) (*domain.User, error) {
			return nil, repository.ErrUserNotFound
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
		"password123",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf(
			"expected ErrInvalidCredentials, got %v",
			err,
		)
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	hash, err := security.HashPassword("correct-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := &mockUserRepository{
		findByEmailFn: func(
			_ context.Context,
			_ string,
		) (*domain.User, error) {
			return &domain.User{
				ID:           "user-123",
				Email:        "user@example.com",
				PasswordHash: hash,
			}, nil
		},
	}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	_, _, err = svc.Login(
		context.Background(),
		"user@example.com",
		"wrong-password",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf(
			"expected ErrInvalidCredentials, got %v",
			err,
		)
	}
}

func TestAuthService_Login_TokenGenerationError(t *testing.T) {
	hash, err := security.HashPassword("correct-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := &mockUserRepository{
		findByEmailFn: func(
			_ context.Context,
			_ string,
		) (*domain.User, error) {
			return &domain.User{
				ID:           "user-123",
				Email:        "user@example.com",
				PasswordHash: hash,
			}, nil
		},
	}

	tokenManager := &mockTokenManager{
		generateTokenPairFn: func(
			_ string,
		) (*security.TokenPair, error) {
			return nil, errors.New("signing failure")
		},
	}

	svc := NewAuthService(
		repo,
		tokenManager,
		&mockRefreshTokenRepository{},
	)

	_, _, err = svc.Login(
		context.Background(),
		"user@example.com",
		"correct-password",
	)

	if err == nil {
		t.Fatal("expected token generation error")
	}

	if !strings.Contains(
		err.Error(),
		"service: generate tokens",
	) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestAuthService_Login_Success(t *testing.T) {
	hash, err := security.HashPassword("correct-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := &domain.User{
		ID:           "user-123",
		Email:        "user@example.com",
		PasswordHash: hash,
	}

	repo := &mockUserRepository{
		findByEmailFn: func(
			_ context.Context,
			email string,
		) (*domain.User, error) {
			if email != "user@example.com" {
				t.Fatalf(
					"unexpected email: %s",
					email,
				)
			}

			return user, nil
		},
	}

	tokens := &security.TokenPair{
		AccessToken:      "access-token",
		RefreshToken:     "refresh-token",
		RefreshJTI:       "jti-123",
		RefreshExpiresIn: 7 * 24 * time.Hour,
	}

	tokenManager := &mockTokenManager{
		generateTokenPairFn: func(
			userID string,
		) (*security.TokenPair, error) {
			if userID != "user-123" {
				t.Fatalf(
					"unexpected user ID: %s",
					userID,
				)
			}

			return tokens, nil
		},
	}

	refreshRepo := &mockRefreshTokenRepository{
		storeFn: func(
			_ context.Context,
			jti string,
			userID string,
			ttl time.Duration,
		) error {
			if jti != "jti-123" {
				t.Fatalf("expected jti-123, got %s", jti)
			}

			if userID != "user-123" {
				t.Fatalf("expected user-123, got %s", userID)
			}

			if ttl != 7*24*time.Hour {
				t.Fatalf(
					"expected 7 day TTL, got %v",
					ttl,
				)
			}

			return nil
		},
	}

	svc := NewAuthService(
		repo,
		tokenManager,
		refreshRepo,
	)

	gotUser, gotTokens, err := svc.Login(
		context.Background(),
		" USER@Example.COM ",
		"correct-password",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotUser.ID != "user-123" {
		t.Fatalf(
			"expected user-123, got %s",
			gotUser.ID,
		)
	}

	if gotTokens != tokens {
		t.Fatal("expected returned token pair")
	}
}

func TestAuthService_Login_RefreshTokenStoreError(t *testing.T) {
	hash, err := security.HashPassword("correct-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := &mockUserRepository{
		findByEmailFn: func(
			_ context.Context,
			_ string,
		) (*domain.User, error) {
			return &domain.User{
				ID:           "user-123",
				Email:        "user@example.com",
				PasswordHash: hash,
			}, nil
		},
	}

	tokens := &security.TokenPair{
		AccessToken:      "access-token",
		RefreshToken:     "refresh-token",
		RefreshJTI:       "jti-123",
		RefreshExpiresIn: 7 * 24 * time.Hour,
	}

	tokenManager := &mockTokenManager{
		generateTokenPairFn: func(
			_ string,
		) (*security.TokenPair, error) {
			return tokens, nil
		},
	}

	refreshRepo := &mockRefreshTokenRepository{
		storeFn: func(
			_ context.Context,
			_ string,
			_ string,
			_ time.Duration,
		) error {
			return errors.New("redis unavailable")
		},
	}

	svc := NewAuthService(
		repo,
		tokenManager,
		refreshRepo,
	)

	_, _, err = svc.Login(
		context.Background(),
		"user@example.com",
		"correct-password",
	)

	if err == nil {
		t.Fatal("expected refresh token storage error")
	}

	if !strings.Contains(
		err.Error(),
		"service: store refresh token",
	) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAuthService_Login_RepositoryError(t *testing.T) {
	repo := &mockUserRepository{
		findByEmailFn: func(
			_ context.Context,
			_ string,
		) (*domain.User, error) {
			return nil, errors.New("database unavailable")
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
		"password123",
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(
		err.Error(),
		"service: find user",
	) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestAuthService_Refresh_InvalidToken(t *testing.T) {
	tokenManager := &mockTokenManager{
		validateRefreshTokenFn: func(
			_ string,
		) (string, string, error) {
			return "", "", errors.New("invalid token")
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		&mockRefreshTokenRepository{},
	)

	_, err := svc.Refresh(
		context.Background(),
		"bad-token",
	)

	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf(
			"expected ErrInvalidRefreshToken, got %v",
			err,
		)
	}
}

func TestAuthService_Refresh_Success(t *testing.T) {
	expectedTokens := &security.TokenPair{
		AccessToken:      "new-access",
		RefreshToken:     "new-refresh",
		RefreshJTI:       "jti-new",
		RefreshExpiresIn: 7 * 24 * time.Hour,
	}

	tokenManager := &mockTokenManager{
		validateRefreshTokenFn: func(
			token string,
		) (string, string, error) {
			if token != "old-refresh" {
				t.Fatalf(
					"unexpected token: %s",
					token,
				)
			}

			return "user-123", "jti-old", nil
		},

		generateTokenPairFn: func(
			userID string,
		) (*security.TokenPair, error) {
			if userID != "user-123" {
				t.Fatalf(
					"unexpected user ID: %s",
					userID,
				)
			}

			return expectedTokens, nil
		},
	}

	refreshRepo := &mockRefreshTokenRepository{
		rotateFn: func(
			_ context.Context,
			oldJTI string,
			newJTI string,
			userID string,
			ttl time.Duration,
		) error {
			if oldJTI != "jti-old" {
				t.Fatalf(
					"unexpected old JTI: %s",
					oldJTI,
				)
			}

			if newJTI != "jti-new" {
				t.Fatalf(
					"unexpected new JTI: %s",
					newJTI,
				)
			}

			if userID != "user-123" {
				t.Fatalf(
					"unexpected user ID: %s",
					userID,
				)
			}

			if ttl != 7*24*time.Hour {
				t.Fatalf(
					"unexpected TTL: %v",
					ttl,
				)
			}

			return nil
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		refreshRepo,
	)

	tokens, err := svc.Refresh(
		context.Background(),
		"old-refresh",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tokens != expectedTokens {
		t.Fatal("expected new token pair")
	}
}

func TestAuthService_Refresh_TokenNotFound(t *testing.T) {
	tokenManager := &mockTokenManager{
		validateRefreshTokenFn: func(
			_ string,
		) (string, string, error) {
			return "user-123", "jti-old", nil
		},

		generateTokenPairFn: func(
			_ string,
		) (*security.TokenPair, error) {
			return &security.TokenPair{
				AccessToken:      "new-access",
				RefreshToken:     "new-refresh",
				RefreshJTI:       "jti-new",
				RefreshExpiresIn: 7 * 24 * time.Hour,
			}, nil
		},
	}

	refreshRepo := &mockRefreshTokenRepository{
		rotateFn: func(
			_ context.Context,
			_ string,
			_ string,
			_ string,
			_ time.Duration,
		) error {
			return repository.ErrRefreshTokenNotFound
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		refreshRepo,
	)

	_, err := svc.Refresh(
		context.Background(),
		"old-refresh",
	)

	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf(
			"expected ErrInvalidRefreshToken, got %v",
			err,
		)
	}
}

func TestAuthService_Refresh_UserMismatch(t *testing.T) {
	tokenManager := &mockTokenManager{
		validateRefreshTokenFn: func(
			_ string,
		) (string, string, error) {
			return "user-123", "jti-old", nil
		},

		generateTokenPairFn: func(
			_ string,
		) (*security.TokenPair, error) {
			return &security.TokenPair{
				AccessToken:      "new-access",
				RefreshToken:     "new-refresh",
				RefreshJTI:       "jti-new",
				RefreshExpiresIn: 7 * 24 * time.Hour,
			}, nil
		},
	}

	refreshRepo := &mockRefreshTokenRepository{
		rotateFn: func(
			_ context.Context,
			_ string,
			_ string,
			_ string,
			_ time.Duration,
		) error {
			return repository.ErrRefreshTokenUserMismatch
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		refreshRepo,
	)

	_, err := svc.Refresh(
		context.Background(),
		"old-refresh",
	)

	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf(
			"expected ErrInvalidRefreshToken, got %v",
			err,
		)
	}
}

func TestAuthService_Refresh_RotateError(t *testing.T) {
	tokenManager := &mockTokenManager{
		validateRefreshTokenFn: func(
			_ string,
		) (string, string, error) {
			return "user-123", "jti-old", nil
		},

		generateTokenPairFn: func(
			_ string,
		) (*security.TokenPair, error) {
			return &security.TokenPair{
				AccessToken:      "new-access",
				RefreshToken:     "new-refresh",
				RefreshJTI:       "jti-new",
				RefreshExpiresIn: 7 * 24 * time.Hour,
			}, nil
		},
	}

	refreshRepo := &mockRefreshTokenRepository{
		rotateFn: func(
			_ context.Context,
			_ string,
			_ string,
			_ string,
			_ time.Duration,
		) error {
			return errors.New("redis unavailable")
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		refreshRepo,
	)

	_, err := svc.Refresh(
		context.Background(),
		"old-refresh",
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(
		err.Error(),
		"service: rotate refresh token",
	) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestAuthService_ValidateAccessToken_Success(t *testing.T) {
	tokenManager := &mockTokenManager{
		validateAccessTokenFn: func(
			token string,
		) (string, error) {
			if token != "valid-token" {
				t.Fatalf(
					"unexpected token: %s",
					token,
				)
			}

			return "user-123", nil
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		&mockRefreshTokenRepository{},
	)

	userID, err := svc.ValidateAccessToken("valid-token")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if userID != "user-123" {
		t.Fatalf(
			"expected user-123, got %s",
			userID,
		)
	}
}

func TestAuthService_ValidateAccessToken_Invalid(t *testing.T) {
	tokenManager := &mockTokenManager{
		validateAccessTokenFn: func(
			_ string,
		) (string, error) {
			return "", errors.New("invalid token")
		},
	}

	svc := NewAuthService(
		&mockUserRepository{},
		tokenManager,
		&mockRefreshTokenRepository{},
	)

	_, err := svc.ValidateAccessToken("bad-token")

	if !errors.Is(err, ErrInvalidAccessToken) {
		t.Fatalf(
			"expected ErrInvalidAccessToken, got %v",
			err,
		)
	}
}

func TestAuthService_GetUser_Success(t *testing.T) {
	user := &domain.User{
		ID:    "user-123",
		Email: "user@example.com",
	}

	repo := &mockUserRepository{
		findByIDFn: func(
			_ context.Context,
			id string,
		) (*domain.User, error) {
			if id != "user-123" {
				t.Fatalf(
					"unexpected user ID: %s",
					id,
				)
			}

			return user, nil
		},
	}

	svc := NewAuthService(
		repo,
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)

	got, err := svc.GetUser(
		context.Background(),
		"user-123",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != user {
		t.Fatal("expected returned user")
	}
}

func TestAuthService_GetUser_NotFound(t *testing.T) {
	repo := &mockUserRepository{
		findByIDFn: func(
			_ context.Context,
			_ string,
		) (*domain.User, error) {
			return nil, repository.ErrUserNotFound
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

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf(
			"expected ErrUserNotFound, got %v",
			err,
		)
	}
}

func TestAuthService_Logout(t *testing.T) {
	redisUnavailableErr := errors.New("redis unavailable")

	tests := []struct {
		name            string
		userID          string
		validatedUserID string
		jti             string
		validateErr     error
		revokeErr       error
		wantErr         error
		wantRevoke      bool
	}{
		{
			name:   "success",
			userID: "user-1", validatedUserID: "user-1", jti: "jti-1",
			wantRevoke: true,
		},
		{
			name:   "invalid token",
			userID: "user-1", validateErr: errors.New("invalid signature"),
			wantErr: ErrInvalidRefreshToken,
		},
		{
			name:   "token belongs to another user",
			userID: "user-1", validatedUserID: "user-2", jti: "jti-2",
			wantErr: ErrInvalidRefreshToken,
		},
		{
			name:   "missing family",
			userID: "user-1", validatedUserID: "user-1", jti: "jti-3",
			revokeErr: repository.ErrRefreshTokenNotFound,
			wantErr:   ErrInvalidRefreshToken, wantRevoke: true,
		},
		{
			name:   "repository failure",
			userID: "user-1", validatedUserID: "user-1", jti: "jti-4",
			revokeErr:  redisUnavailableErr,
			wantErr:    redisUnavailableErr,
			wantRevoke: true,
		},
		{
			name:   "empty authenticated user",
			userID: "", validatedUserID: "user-1", jti: "jti-5",
			wantErr: ErrInvalidRefreshToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validated := false
			revoked := false
			tokenManager := &mockTokenManager{
				validateRefreshTokenFn: func(token string) (string, string, error) {
					validated = true
					if token != "refresh-token" {
						t.Fatalf("unexpected token: %q", token)
					}
					return tt.validatedUserID, tt.jti, tt.validateErr
				},
			}
			repo := &mockRefreshTokenRepository{
				revokeFamilyFn: func(_ context.Context, jti, userID string) error {
					revoked = true
					if jti != tt.jti || userID != tt.userID {
						t.Fatalf("RevokeFamily(%q, %q), want (%q, %q)", jti, userID, tt.jti, tt.userID)
					}
					return tt.revokeErr
				},
			}
			svc := NewAuthService(&mockUserRepository{}, tokenManager, repo)
			err := svc.Logout(context.Background(), tt.userID, "refresh-token")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Logout() error = %v, want %v", err, tt.wantErr)
			}
			if validated != (tt.userID != "") {
				t.Fatalf("token validation called = %v", validated)
			}
			if revoked != tt.wantRevoke {
				t.Fatalf("family revocation called = %v, want %v", revoked, tt.wantRevoke)
			}
		})
	}
}

func TestAuthService_Logout_EmptyRefreshToken(t *testing.T) {
	svc := NewAuthService(
		&mockUserRepository{},
		&mockTokenManager{},
		&mockRefreshTokenRepository{},
	)
	if err := svc.Logout(context.Background(), "user-1", " "); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Logout() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
}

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
