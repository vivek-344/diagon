package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	authv1 "github.com/vivek-344/diagon/gen/auth/v1"
	"github.com/vivek-344/diagon/services/auth/internal/domain"
	"github.com/vivek-344/diagon/services/auth/internal/security"
	"github.com/vivek-344/diagon/services/auth/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newTestAuthHandler(
	t *testing.T,
	authService *mockAuthService,
) *AuthHandler {
	t.Helper()

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	return NewAuthHandler(
		authService,
		logger,
	)
}

func newTestAuthHandlerWithLogs(
	t *testing.T,
	authService *mockAuthService,
) (*AuthHandler, *strings.Builder) {
	t.Helper()

	var output strings.Builder

	logger := slog.New(
		slog.NewJSONHandler(&output, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}),
	)

	return NewAuthHandler(authService, logger), &output
}

func TestAuthHandler_Register_Success(t *testing.T) {
	createdAt := time.Date(
		2026, 9, 19, 10, 0, 0, 0, time.UTC,
	)

	authService := &mockAuthService{
		registerFn: func(
			_ context.Context,
			email string,
			password string,
		) (*domain.User, error) {
			if email != "user@example.com" {
				t.Fatalf("unexpected email: %q", email)
			}

			if password != "password123" {
				t.Fatalf("unexpected password")
			}

			return &domain.User{
				ID:        "user-123",
				Email:     email,
				CreatedAt: createdAt,
			}, nil
		},
	}

	handler := newTestAuthHandler(t, authService)

	response, err := handler.Register(
		context.Background(),
		&authv1.RegisterRequest{
			Email:    "user@example.com",
			Password: "password123",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if response == nil || response.GetUser() == nil {
		t.Fatal("expected user response")
	}

	user := response.GetUser()

	if user.GetId() != "user-123" {
		t.Fatalf("expected user-123, got %q", user.GetId())
	}

	if user.GetEmail() != "user@example.com" {
		t.Fatalf("unexpected email: %q", user.GetEmail())
	}

	if !user.GetCreatedAt().AsTime().Equal(createdAt) {
		t.Fatalf("unexpected created_at")
	}
}

func TestAuthHandler_Register_LogsSuccess(t *testing.T) {
	authService := &mockAuthService{
		registerFn: func(
			_ context.Context,
			email string,
			_ string,
		) (*domain.User, error) {
			return &domain.User{
				ID:    "user-123",
				Email: email,
			}, nil
		},
	}

	handler, logs := newTestAuthHandlerWithLogs(t, authService)

	_, err := handler.Register(
		context.Background(),
		&authv1.RegisterRequest{
			Email:    "user@example.com",
			Password: "password123",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := logs.String()

	if !strings.Contains(output, "user registered") {
		t.Fatal("expected registration success log")
	}

	if !strings.Contains(output, "user-123") {
		t.Fatal("expected user ID in registration log")
	}

	if strings.Contains(output, "password123") {
		t.Fatal("registration log contains password")
	}
}

func TestAuthHandler_Register_InvalidEmail(t *testing.T) {
	authService := &mockAuthService{
		registerFn: func(
			context.Context,
			string,
			string,
		) (*domain.User, error) {
			return nil, service.ErrInvalidEmail
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Register(
		context.Background(),
		&authv1.RegisterRequest{
			Email:    "invalid",
			Password: "password123",
		},
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %s", status.Code(err))
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error")
	}

	if st.Message() != service.ErrInvalidEmail.Error() {
		t.Fatalf("unexpected error message: %q", st.Message())
	}
}

func TestAuthHandler_Register_InvalidPassword(t *testing.T) {
	authService := &mockAuthService{
		registerFn: func(
			context.Context,
			string,
			string,
		) (*domain.User, error) {
			return nil, service.ErrInvalidPassword
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Register(
		context.Background(),
		&authv1.RegisterRequest{
			Email:    "user@example.com",
			Password: "short",
		},
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %s", status.Code(err))
	}
}

func TestAuthHandler_Register_EmailExists(t *testing.T) {
	authService := &mockAuthService{
		registerFn: func(
			context.Context,
			string,
			string,
		) (*domain.User, error) {
			return nil, service.ErrEmailExists
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Register(
		context.Background(),
		&authv1.RegisterRequest{
			Email:    "user@example.com",
			Password: "password123",
		},
	)

	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("expected AlreadyExists, got %s", status.Code(err))
	}
}

func TestAuthHandler_Register_InternalError(t *testing.T) {
	authService := &mockAuthService{
		registerFn: func(
			context.Context,
			string,
			string,
		) (*domain.User, error) {
			return nil, errors.New("database failure")
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Register(
		context.Background(),
		&authv1.RegisterRequest{
			Email:    "user@example.com",
			Password: "password123",
		},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf("expected Internal, got %s", status.Code(err))
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Message() != "failed to register user" {
		t.Fatalf("unexpected message: %q", st.Message())
	}
}

func TestAuthHandler_Login_Success(t *testing.T) {
	createdAt := time.Date(
		2026, 9, 19, 10, 0, 0, 0, time.UTC,
	)

	expectedTokens := &security.TokenPair{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
	}

	authService := &mockAuthService{
		loginFn: func(
			_ context.Context,
			email string,
			password string,
		) (*domain.User, *security.TokenPair, error) {
			if email != "user@example.com" {
				t.Fatalf("unexpected email: %q", email)
			}

			if password != "password123" {
				t.Fatal("unexpected password")
			}

			return &domain.User{
					ID:        "user-123",
					Email:     email,
					CreatedAt: createdAt,
				},
				expectedTokens,
				nil
		},
	}

	handler := newTestAuthHandler(t, authService)

	response, err := handler.Login(
		context.Background(),
		&authv1.LoginRequest{
			Email:    "user@example.com",
			Password: "password123",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if response == nil {
		t.Fatal("expected response")
	}

	user := response.GetUser()
	if user == nil {
		t.Fatal("expected user")
	}

	if user.GetId() != "user-123" {
		t.Fatalf("unexpected user ID: %q", user.GetId())
	}

	tokens := response.GetTokens()
	if tokens == nil {
		t.Fatal("expected tokens")
	}

	if tokens.GetAccessToken() != "access-token" {
		t.Fatal("unexpected access token")
	}

	if tokens.GetRefreshToken() != "refresh-token" {
		t.Fatal("unexpected refresh token")
	}
}

func TestAuthHandler_Login_LogsSuccess(t *testing.T) {
	authService := &mockAuthService{
		loginFn: func(
			_ context.Context,
			email string,
			_ string,
		) (*domain.User, *security.TokenPair, error) {
			return &domain.User{
					ID:    "user-123",
					Email: email,
				},
				&security.TokenPair{
					AccessToken:  "secret-access-token",
					RefreshToken: "secret-refresh-token",
				},
				nil
		},
	}

	handler, logs := newTestAuthHandlerWithLogs(t, authService)

	_, err := handler.Login(
		context.Background(),
		&authv1.LoginRequest{
			Email:    "user@example.com",
			Password: "secret-password",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := logs.String()

	if !strings.Contains(output, "user authenticated") {
		t.Fatal("expected login success log")
	}

	if !strings.Contains(output, "user-123") {
		t.Fatal("expected user ID in login log")
	}

	for _, secret := range []string{
		"secret-password",
		"secret-access-token",
		"secret-refresh-token",
	} {
		if strings.Contains(output, secret) {
			t.Fatalf("login log contains sensitive value: %s", secret)
		}
	}
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	authService := &mockAuthService{
		loginFn: func(
			context.Context,
			string,
			string,
		) (*domain.User, *security.TokenPair, error) {
			return nil, nil, service.ErrInvalidCredentials
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Login(
		context.Background(),
		&authv1.LoginRequest{
			Email:    "user@example.com",
			Password: "wrong",
		},
	)

	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated, got %s", status.Code(err))
	}
}

func TestAuthHandler_Login_InternalError(t *testing.T) {
	authService := &mockAuthService{
		loginFn: func(
			context.Context,
			string,
			string,
		) (*domain.User, *security.TokenPair, error) {
			return nil, nil, errors.New("database failure")
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Login(
		context.Background(),
		&authv1.LoginRequest{},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf("expected Internal, got %s", status.Code(err))
	}
}

func TestAuthHandler_Refresh_Success(t *testing.T) {
	authService := &mockAuthService{
		refreshFn: func(
			_ context.Context,
			refreshToken string,
		) (*security.TokenPair, error) {
			if refreshToken != "refresh-token" {
				t.Fatal("unexpected refresh token")
			}

			return &security.TokenPair{
				AccessToken:  "new-access-token",
				RefreshToken: "new-refresh-token",
			}, nil
		},
	}

	handler := newTestAuthHandler(t, authService)

	response, err := handler.Refresh(
		context.Background(),
		&authv1.RefreshRequest{
			RefreshToken: "refresh-token",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if response == nil || response.GetTokens() == nil {
		t.Fatal("expected tokens response")
	}

	tokens := response.GetTokens()

	if tokens.GetAccessToken() != "new-access-token" {
		t.Fatal("unexpected access token")
	}

	if tokens.GetRefreshToken() != "new-refresh-token" {
		t.Fatal("unexpected refresh token")
	}
}

func TestAuthHandler_Refresh_LogsSuccess(t *testing.T) {
	authService := &mockAuthService{
		refreshFn: func(
			context.Context,
			string,
		) (*security.TokenPair, error) {
			return &security.TokenPair{
				AccessToken:  "secret-new-access-token",
				RefreshToken: "secret-new-refresh-token",
			}, nil
		},
	}

	handler, logs := newTestAuthHandlerWithLogs(t, authService)

	_, err := handler.Refresh(
		context.Background(),
		&authv1.RefreshRequest{
			RefreshToken: "secret-old-refresh-token",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := logs.String()

	if !strings.Contains(output, "refresh token rotated") {
		t.Fatal("expected refresh rotation log")
	}

	for _, secret := range []string{
		"secret-old-refresh-token",
		"secret-new-access-token",
		"secret-new-refresh-token",
	} {
		if strings.Contains(output, secret) {
			t.Fatalf("refresh log contains sensitive value: %s", secret)
		}
	}
}

func TestAuthHandler_Refresh_InvalidToken(t *testing.T) {
	authService := &mockAuthService{
		refreshFn: func(
			context.Context,
			string,
		) (*security.TokenPair, error) {
			return nil, service.ErrInvalidRefreshToken
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Refresh(
		context.Background(),
		&authv1.RefreshRequest{
			RefreshToken: "invalid-token",
		},
	)

	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated, got %s", status.Code(err))
	}
}

func TestAuthHandler_Refresh_InternalError(t *testing.T) {
	authService := &mockAuthService{
		refreshFn: func(
			context.Context,
			string,
		) (*security.TokenPair, error) {
			return nil, errors.New("redis/database failure")
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.Refresh(
		context.Background(),
		&authv1.RefreshRequest{
			RefreshToken: "refresh-token",
		},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf("expected Internal, got %s", status.Code(err))
	}
}

func TestAuthHandler_ValidateAccessToken_Success(t *testing.T) {
	authService := &mockAuthService{
		validateAccessTokenFn: func(
			accessToken string,
		) (string, error) {
			if accessToken != "access-token" {
				t.Fatal("unexpected access token")
			}

			return "user-123", nil
		},
	}

	handler := newTestAuthHandler(t, authService)

	response, err := handler.ValidateAccessToken(
		context.Background(),
		&authv1.ValidateAccessTokenRequest{
			AccessToken: "access-token",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if response.GetUserId() != "user-123" {
		t.Fatalf("unexpected user ID: %q", response.GetUserId())
	}
}

func TestAuthHandler_ValidateAccessToken_InvalidToken(t *testing.T) {
	authService := &mockAuthService{
		validateAccessTokenFn: func(
			string,
		) (string, error) {
			return "", service.ErrInvalidAccessToken
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.ValidateAccessToken(
		context.Background(),
		&authv1.ValidateAccessTokenRequest{
			AccessToken: "invalid-token",
		},
	)

	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated, got %s", status.Code(err))
	}
}

func TestAuthHandler_ValidateAccessToken_InternalError(t *testing.T) {
	authService := &mockAuthService{
		validateAccessTokenFn: func(
			string,
		) (string, error) {
			return "", errors.New("unexpected failure")
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.ValidateAccessToken(
		context.Background(),
		&authv1.ValidateAccessTokenRequest{
			AccessToken: "access-token",
		},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf("expected Internal, got %s", status.Code(err))
	}
}

func TestAuthHandler_GetUser_Success(t *testing.T) {
	createdAt := time.Date(
		2026, 9, 19, 10, 0, 0, 0, time.UTC,
	)

	authService := &mockAuthService{
		getUserFn: func(
			_ context.Context,
			userID string,
		) (*domain.User, error) {
			if userID != "user-123" {
				t.Fatalf("unexpected user ID: %q", userID)
			}

			return &domain.User{
				ID:        "user-123",
				Email:     "user@example.com",
				CreatedAt: createdAt,
			}, nil
		},
	}

	handler := newTestAuthHandler(t, authService)

	response, err := handler.GetUser(
		context.Background(),
		&authv1.GetUserRequest{
			UserId: "user-123",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	user := response.GetUser()

	if user == nil {
		t.Fatal("expected user")
	}

	if user.GetId() != "user-123" {
		t.Fatalf("unexpected user ID: %q", user.GetId())
	}

	if user.GetEmail() != "user@example.com" {
		t.Fatalf("unexpected email: %q", user.GetEmail())
	}

	if !user.GetCreatedAt().AsTime().Equal(createdAt) {
		t.Fatal("unexpected created_at")
	}
}

func TestAuthHandler_GetUser_NotFound(t *testing.T) {
	authService := &mockAuthService{
		getUserFn: func(
			context.Context,
			string,
		) (*domain.User, error) {
			return nil, service.ErrUserNotFound
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.GetUser(
		context.Background(),
		&authv1.GetUserRequest{
			UserId: "missing-user",
		},
	)

	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound, got %s", status.Code(err))
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Message() != "user not found" {
		t.Fatalf("unexpected message: %q", st.Message())
	}
}

func TestAuthHandler_GetUser_InternalError(t *testing.T) {
	authService := &mockAuthService{
		getUserFn: func(
			context.Context,
			string,
		) (*domain.User, error) {
			return nil, errors.New("database failure")
		},
	}

	handler := newTestAuthHandler(t, authService)

	_, err := handler.GetUser(
		context.Background(),
		&authv1.GetUserRequest{
			UserId: "user-123",
		},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf("expected Internal, got %s", status.Code(err))
	}
}

func TestAuthHandler_Logout(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		called := false
		svc := &mockAuthService{
			logoutFn: func(_ context.Context, userID, token string) error {
				called = true
				if userID != "user-1" || token != "refresh-1" {
					t.Fatalf("Logout(%q, %q)", userID, token)
				}
				return nil
			},
		}
		h := newTestAuthHandler(t, svc)
		response, err := h.Logout(context.Background(), &authv1.LogoutRequest{UserId: "user-1", RefreshToken: "refresh-1"})
		if err != nil {
			t.Fatalf("Logout() error = %v", err)
		}
		if !called || response == nil || !response.GetLoggedOut() {
			t.Fatalf("unexpected result: called=%v response=%v", called, response)
		}
	})

	t.Run("invalid refresh token", func(t *testing.T) {
		svc := &mockAuthService{logoutFn: func(context.Context, string, string) error { return service.ErrInvalidRefreshToken }}
		h := newTestAuthHandler(t, svc)
		_, err := h.Logout(context.Background(), &authv1.LogoutRequest{UserId: "user-1", RefreshToken: "bad"})
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("code = %s, want Unauthenticated", status.Code(err))
		}
	})

	t.Run("invalid request", func(t *testing.T) {
		h := newTestAuthHandler(t, &mockAuthService{})
		_, err := h.Logout(context.Background(), &authv1.LogoutRequest{UserId: "user-1"})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("code = %s, want InvalidArgument", status.Code(err))
		}
	})

	t.Run("internal error", func(t *testing.T) {
		svc := &mockAuthService{logoutFn: func(context.Context, string, string) error { return errors.New("redis down") }}
		h := newTestAuthHandler(t, svc)
		_, err := h.Logout(context.Background(), &authv1.LogoutRequest{UserId: "user-1", RefreshToken: "refresh-1"})
		if status.Code(err) != codes.Internal {
			t.Fatalf("code = %s, want Internal", status.Code(err))
		}
	})
}
