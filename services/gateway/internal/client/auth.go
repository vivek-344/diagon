package client

import (
	"context"
	"fmt"

	authv1 "github.com/vivek-344/diagon/gen/auth/v1"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

type AuthClient struct {
	client authv1.AuthServiceClient
	conn   *grpc.ClientConn
}

func NewAuthClient(
	address string,
	opts ...grpc.DialOption,
) (*AuthClient, error) {
	dialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
		grpc.WithStatsHandler(
			otelgrpc.NewClientHandler(),
		),
	}

	conn, err := grpc.NewClient(
		address,
		append(dialOptions, opts...)...,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"client: create auth connection: %w",
			err,
		)
	}

	return &AuthClient{
		client: authv1.NewAuthServiceClient(conn),
		conn:   conn,
	}, nil
}

func (c *AuthClient) Close() error {
	return c.conn.Close()
}

func (c *AuthClient) Register(
	ctx context.Context,
	email string,
	password string,
) (*authv1.RegisterResponse, error) {
	ctx = withRequestIDMetadata(ctx)

	return c.client.Register(
		ctx,
		&authv1.RegisterRequest{
			Email:    email,
			Password: password,
		},
	)
}

func (c *AuthClient) Login(
	ctx context.Context,
	email string,
	password string,
) (*authv1.LoginResponse, error) {
	ctx = withRequestIDMetadata(ctx)

	return c.client.Login(
		ctx,
		&authv1.LoginRequest{
			Email:    email,
			Password: password,
		},
	)
}

func (c *AuthClient) Refresh(
	ctx context.Context,
	refreshToken string,
) (*authv1.RefreshResponse, error) {
	ctx = withRequestIDMetadata(ctx)

	return c.client.Refresh(
		ctx,
		&authv1.RefreshRequest{
			RefreshToken: refreshToken,
		},
	)
}

func (c *AuthClient) Logout(
	ctx context.Context,
	userID string,
	refreshToken string,
) (*authv1.LogoutResponse, error) {
	ctx = withRequestIDMetadata(ctx)
	return c.client.Logout(ctx, &authv1.LogoutRequest{
		UserId:       userID,
		RefreshToken: refreshToken,
	})
}

func (c *AuthClient) ValidateAccessToken(
	ctx context.Context,
	accessToken string,
) (*authv1.ValidateAccessTokenResponse, error) {
	ctx = withRequestIDMetadata(ctx)

	return c.client.ValidateAccessToken(
		ctx,
		&authv1.ValidateAccessTokenRequest{
			AccessToken: accessToken,
		},
	)
}

func (c *AuthClient) GetUser(
	ctx context.Context,
	userID string,
) (*authv1.GetUserResponse, error) {
	ctx = withRequestIDMetadata(ctx)

	return c.client.GetUser(
		ctx,
		&authv1.GetUserRequest{
			UserId: userID,
		},
	)
}

func (c *AuthClient) CheckReady(
	ctx context.Context,
) error {
	client := grpc_health_v1.NewHealthClient(c.conn)

	response, err := client.Check(
		ctx,
		&grpc_health_v1.HealthCheckRequest{},
	)
	if err != nil {
		return fmt.Errorf(
			"auth health check: %w",
			err,
		)
	}

	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
		return fmt.Errorf(
			"auth service is not serving: %s",
			response.GetStatus(),
		)
	}

	return nil
}
