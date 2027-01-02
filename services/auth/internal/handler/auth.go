package handler

import (
	"context"
	"errors"
	"log/slog"

	authv1 "github.com/vivek-344/diagon/gen/auth/v1"
	"github.com/vivek-344/diagon/services/auth/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHandler struct {
	authv1.UnimplementedAuthServiceServer

	authService AuthService
	logger      *slog.Logger
}

func NewAuthHandler(
	authService AuthService,
	logger *slog.Logger,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

func (h *AuthHandler) Register(
	ctx context.Context,
	req *authv1.RegisterRequest,
) (*authv1.RegisterResponse, error) {
	user, err := h.authService.Register(
		ctx,
		req.GetEmail(),
		req.GetPassword(),
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidEmail) ||
			errors.Is(err, service.ErrInvalidPassword) ||
			errors.Is(err, service.ErrEmailExists) {
			h.logger.Warn(
				"registration rejected",
				"reason", err.Error(),
			)
		} else {
			h.logger.Error(
				"failed to register user",
				"error", err,
			)
		}

		switch {
		case errors.Is(err, service.ErrInvalidEmail):
			return nil, status.Error(
				codes.InvalidArgument,
				err.Error(),
			)

		case errors.Is(err, service.ErrInvalidPassword):
			return nil, status.Error(
				codes.InvalidArgument,
				err.Error(),
			)

		case errors.Is(err, service.ErrEmailExists):
			return nil, status.Error(
				codes.AlreadyExists,
				err.Error(),
			)

		default:
			return nil, status.Error(
				codes.Internal,
				"failed to register user",
			)
		}
	}

	h.logger.Info(
		"user registered",
		"user_id", user.ID,
	)

	return &authv1.RegisterResponse{
		User: &authv1.User{
			Id:        user.ID,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
		},
	}, nil
}

func (h *AuthHandler) Login(
	ctx context.Context,
	req *authv1.LoginRequest,
) (*authv1.LoginResponse, error) {
	user, tokens, err := h.authService.Login(
		ctx,
		req.GetEmail(),
		req.GetPassword(),
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			h.logger.Warn("login rejected")
			return nil, status.Error(
				codes.Unauthenticated,
				err.Error(),
			)
		}

		h.logger.Error(
			"failed to login user",
			"error", err,
		)

		return nil, status.Error(
			codes.Internal,
			"failed to authenticate user",
		)
	}

	h.logger.Info(
		"user authenticated",
		"user_id", user.ID,
	)

	return &authv1.LoginResponse{
		User: &authv1.User{
			Id:        user.ID,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
		},
		Tokens: &authv1.TokenPair{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		},
	}, nil
}

func (h *AuthHandler) Refresh(
	ctx context.Context,
	req *authv1.RefreshRequest,
) (*authv1.RefreshResponse, error) {
	tokens, err := h.authService.Refresh(
		ctx,
		req.GetRefreshToken(),
	)
	if err != nil {
		if errors.Is(err, service.ErrRefreshTokenReused) {
			h.logger.Warn("refresh token reuse detected, session revoked")

			// The client gets the same answer as for any invalid token.
			return nil, status.Error(
				codes.Unauthenticated,
				service.ErrInvalidRefreshToken.Error(),
			)
		}

		if errors.Is(err, service.ErrInvalidRefreshToken) {
			h.logger.Warn("refresh token rejected")
			return nil, status.Error(
				codes.Unauthenticated,
				err.Error(),
			)
		}

		h.logger.Error(
			"failed to refresh token",
			"error", err,
		)

		return nil, status.Error(
			codes.Internal,
			"failed to refresh token",
		)
	}

	h.logger.Info("refresh token rotated")

	return &authv1.RefreshResponse{
		Tokens: &authv1.TokenPair{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		},
	}, nil
}

func (h *AuthHandler) Logout(
	ctx context.Context,
	req *authv1.LogoutRequest,
) (*authv1.LogoutResponse, error) {
	if req.GetUserId() == "" || req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID and refresh token are required")
	}

	if err := h.authService.Logout(ctx, req.GetUserId(), req.GetRefreshToken()); err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			h.logger.Warn("logout rejected: invalid refresh token")
			return nil, status.Error(codes.Unauthenticated, service.ErrInvalidRefreshToken.Error())
		}

		h.logger.Error("failed to logout user", "error", err)
		return nil, status.Error(codes.Internal, "failed to logout")
	}

	h.logger.Info("user logged out", "user_id", req.GetUserId())
	return &authv1.LogoutResponse{LoggedOut: true}, nil
}

func (h *AuthHandler) ValidateAccessToken(
	ctx context.Context,
	req *authv1.ValidateAccessTokenRequest,
) (*authv1.ValidateAccessTokenResponse, error) {
	userID, err := h.authService.ValidateAccessToken(
		req.GetAccessToken(),
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) {
			h.logger.Warn("invalid access token")
			return nil, status.Error(
				codes.Unauthenticated,
				err.Error(),
			)
		}

		h.logger.Error(
			"failed to validate access token",
			"error", err,
		)

		return nil, status.Error(
			codes.Internal,
			"failed to validate access token",
		)
	}

	return &authv1.ValidateAccessTokenResponse{
		UserId: userID,
	}, nil
}

func (h *AuthHandler) GetUser(
	ctx context.Context,
	req *authv1.GetUserRequest,
) (*authv1.GetUserResponse, error) {
	user, err := h.authService.GetUser(
		ctx,
		req.GetUserId(),
	)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			h.logger.Warn(
				"user lookup returned no result",
				"user_id", req.GetUserId(),
			)

			return nil, status.Error(
				codes.NotFound,
				"user not found",
			)
		}

		h.logger.Error(
			"failed to get user",
			"error", err,
			"user_id", req.GetUserId(),
		)

		return nil, status.Error(
			codes.Internal,
			"failed to get user",
		)
	}

	return &authv1.GetUserResponse{
		User: &authv1.User{
			Id:        user.ID,
			Email:     user.Email,
			CreatedAt: timestamppb.New(user.CreatedAt),
		},
	}, nil
}
