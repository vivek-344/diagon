package client

import (
	"context"
	"net"
	"testing"
	"time"

	authv1 "github.com/vivek-344/diagon/gen/auth/v1"
	"github.com/vivek-344/diagon/services/gateway/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type testAuthServer struct {
	authv1.UnimplementedAuthServiceServer
	requestIDs []string
}

func (s *testAuthServer) captureRequestID(ctx context.Context) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}

	s.requestIDs = append(
		s.requestIDs,
		md.Get("x-request-id")...,
	)
}

func (s *testAuthServer) Register(
	ctx context.Context,
	req *authv1.RegisterRequest,
) (*authv1.RegisterResponse, error) {
	s.captureRequestID(ctx)

	return &authv1.RegisterResponse{
		User: &authv1.User{
			Id:    "user-1",
			Email: req.GetEmail(),
		},
	}, nil
}

func (s *testAuthServer) Login(
	ctx context.Context,
	req *authv1.LoginRequest,
) (*authv1.LoginResponse, error) {
	s.captureRequestID(ctx)

	return &authv1.LoginResponse{
		User: &authv1.User{
			Id:    "user-1",
			Email: req.GetEmail(),
		},
		Tokens: &authv1.TokenPair{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
		},
	}, nil
}

func (s *testAuthServer) Refresh(
	ctx context.Context,
	req *authv1.RefreshRequest,
) (*authv1.RefreshResponse, error) {
	s.captureRequestID(ctx)

	return &authv1.RefreshResponse{
		Tokens: &authv1.TokenPair{
			AccessToken:  "new-access-token",
			RefreshToken: "new-refresh-token",
		},
	}, nil
}

func (s *testAuthServer) ValidateAccessToken(
	ctx context.Context,
	req *authv1.ValidateAccessTokenRequest,
) (*authv1.ValidateAccessTokenResponse, error) {
	s.captureRequestID(ctx)

	if req.GetAccessToken() == "invalid" {
		return nil, status.Error(
			codes.Unauthenticated,
			"invalid token",
		)
	}

	return &authv1.ValidateAccessTokenResponse{
		UserId: "user-1",
	}, nil
}

func (s *testAuthServer) GetUser(
	ctx context.Context,
	req *authv1.GetUserRequest,
) (*authv1.GetUserResponse, error) {
	s.captureRequestID(ctx)

	return &authv1.GetUserResponse{
		User: &authv1.User{
			Id:    req.GetUserId(),
			Email: "user@example.com",
		},
	}, nil
}

func (s *testAuthServer) Logout(
	ctx context.Context,
	req *authv1.LogoutRequest,
) (*authv1.LogoutResponse, error) {
	s.captureRequestID(ctx)
	if req.GetUserId() != "user-1" || req.GetRefreshToken() != "refresh-token" {
		return nil, status.Error(codes.InvalidArgument, "unexpected logout request")
	}
	return &authv1.LogoutResponse{LoggedOut: true}, nil
}

func startTestGRPCServer(
	t *testing.T,
) (string, *testAuthServer) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	authServer := &testAuthServer{}

	authv1.RegisterAuthServiceServer(
		grpcServer,
		authServer,
	)

	healthServer := health.NewServer()

	grpc_health_v1.RegisterHealthServer(
		grpcServer,
		healthServer,
	)

	healthServer.SetServingStatus(
		"",
		grpc_health_v1.HealthCheckResponse_SERVING,
	)

	go func() {
		_ = grpcServer.Serve(listener)
	}()

	t.Cleanup(func() {
		grpcServer.Stop()
		_ = listener.Close()
	})

	return listener.Addr().String(), authServer
}

func TestAuthClient_RPCMethods(t *testing.T) {
	address, _ := startTestGRPCServer(t)

	authClient, err := NewAuthClient(address)
	if err != nil {
		t.Fatal(err)
	}
	defer authClient.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	ctx = middleware.WithRequestID(ctx, "request-123")

	t.Run("Register", func(t *testing.T) {
		response, err := authClient.Register(
			ctx,
			"user@example.com",
			"password",
		)
		if err != nil {
			t.Fatal(err)
		}

		if response.GetUser().GetId() != "user-1" {
			t.Fatalf("unexpected user: %+v", response.GetUser())
		}

		if response.GetUser().GetEmail() != "user@example.com" {
			t.Fatalf("unexpected email: %s", response.GetUser().GetEmail())
		}
	})

	t.Run("Login", func(t *testing.T) {
		response, err := authClient.Login(
			ctx,
			"user@example.com",
			"password",
		)
		if err != nil {
			t.Fatal(err)
		}

		if response.GetTokens().GetAccessToken() != "access-token" {
			t.Fatalf("unexpected access token: %+v", response.GetTokens())
		}
	})

	t.Run("Refresh", func(t *testing.T) {
		response, err := authClient.Refresh(
			ctx,
			"refresh-token",
		)
		if err != nil {
			t.Fatal(err)
		}

		if response.GetTokens().GetRefreshToken() != "new-refresh-token" {
			t.Fatalf("unexpected tokens: %+v", response.GetTokens())
		}
	})

	t.Run("Logout", func(t *testing.T) {
		response, err := authClient.Logout(ctx, "user-1", "refresh-token")
		if err != nil {
			t.Fatal(err)
		}
		if !response.GetLoggedOut() {
			t.Fatal("expected logged_out=true")
		}
	})

	t.Run("ValidateAccessToken", func(t *testing.T) {
		response, err := authClient.ValidateAccessToken(
			ctx,
			"valid-token",
		)
		if err != nil {
			t.Fatal(err)
		}

		if response.GetUserId() != "user-1" {
			t.Fatalf("unexpected user ID: %s", response.GetUserId())
		}
	})

	t.Run("GetUser", func(t *testing.T) {
		response, err := authClient.GetUser(
			ctx,
			"user-1",
		)
		if err != nil {
			t.Fatal(err)
		}

		if response.GetUser().GetEmail() != "user@example.com" {
			t.Fatalf("unexpected user: %+v", response.GetUser())
		}
	})

	t.Run("CheckReady", func(t *testing.T) {
		if err := authClient.CheckReady(ctx); err != nil {
			t.Fatalf("expected health check to succeed: %v", err)
		}
	})
}

func TestAuthClient_RequestIDMetadata(t *testing.T) {
	address, authServer := startTestGRPCServer(t)

	authClient, err := NewAuthClient(address)
	if err != nil {
		t.Fatal(err)
	}
	defer authClient.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	ctx = middleware.WithRequestID(ctx, "gateway-request-456")

	_, err = authClient.ValidateAccessToken(ctx, "valid-token")
	if err != nil {
		t.Fatal(err)
	}

	if len(authServer.requestIDs) != 1 {
		t.Fatalf(
			"expected one request ID, got %v",
			authServer.requestIDs,
		)
	}

	if authServer.requestIDs[0] != "gateway-request-456" {
		t.Fatalf(
			"unexpected request ID: %s",
			authServer.requestIDs[0],
		)
	}
}

func TestAuthClient_ValidateAccessTokenError(t *testing.T) {
	address, _ := startTestGRPCServer(t)

	authClient, err := NewAuthClient(address)
	if err != nil {
		t.Fatal(err)
	}
	defer authClient.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	_, err = authClient.ValidateAccessToken(ctx, "invalid")
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated, got %v", err)
	}
}

func TestAuthClient_CheckReadyUnavailable(t *testing.T) {
	address, _ := startTestGRPCServer(t)

	authClient, err := NewAuthClient(address)
	if err != nil {
		t.Fatal(err)
	}
	defer authClient.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	// The health server is serving in this test. This test instead
	// verifies that a canceled context is propagated as an error.
	canceledCtx, stop := context.WithCancel(ctx)
	stop()

	if err := authClient.CheckReady(canceledCtx); err == nil {
		t.Fatal("expected health check to fail for canceled context")
	}
}

func TestWithRequestIDMetadata_NoRequestID(t *testing.T) {
	ctx := context.Background()

	result := withRequestIDMetadata(ctx)

	if _, ok := metadata.FromOutgoingContext(result); ok {
		t.Fatal("expected no outgoing metadata")
	}
}

type mockHealthServer struct {
	grpc_health_v1.UnimplementedHealthServer

	status grpc_health_v1.HealthCheckResponse_ServingStatus
}

func (s *mockHealthServer) Check(
	ctx context.Context,
	req *grpc_health_v1.HealthCheckRequest,
) (*grpc_health_v1.HealthCheckResponse, error) {
	return &grpc_health_v1.HealthCheckResponse{
		Status: s.status,
	}, nil
}

func TestAuthClient_CheckReady_Serving(t *testing.T) {
	client := newTestAuthClient(t, grpc_health_v1.HealthCheckResponse_SERVING)

	err := client.CheckReady(context.Background())
	if err != nil {
		t.Fatalf("expected CheckReady to succeed, got: %v", err)
	}
}

func TestAuthClient_CheckReady_NotServing(t *testing.T) {
	client := newTestAuthClient(t, grpc_health_v1.HealthCheckResponse_NOT_SERVING)

	err := client.CheckReady(context.Background())
	if err == nil {
		t.Fatal("expected CheckReady to return an error for NOT_SERVING")
	}
}

func newTestAuthClient(
	t *testing.T,
	status grpc_health_v1.HealthCheckResponse_ServingStatus,
) *AuthClient {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("create listener: %v", err)
	}

	grpcServer := grpc.NewServer()

	grpc_health_v1.RegisterHealthServer(
		grpcServer,
		&mockHealthServer{
			status: status,
		},
	)

	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			// The server is stopped during test cleanup.
		}
	}()

	conn, err := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		grpcServer.Stop()
		t.Fatalf("create gRPC client connection: %v", err)
	}

	t.Cleanup(func() {
		_ = conn.Close()
		grpcServer.Stop()
		_ = listener.Close()
	})

	return &AuthClient{
		conn: conn,
	}
}
