package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/vivek-344/diagon/services/auth/internal/config"
	"github.com/vivek-344/diagon/services/auth/internal/handler"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func TestNewGRPCServer_Success(t *testing.T) {
	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	authHandler := handler.NewAuthHandler(nil, logger)

	grpcServer, listener, readiness, err := NewGRPCServer(
		config.AppConfig{
			GRPCPort: 0,
		},
		authHandler,
		logger,
		func(context.Context) error {
			return nil
		},
	)
	if err != nil {
		t.Fatalf("create gRPC server: %v", err)
	}

	if grpcServer == nil {
		t.Fatal("expected gRPC server")
	}
	if listener == nil {
		t.Fatal("expected listener")
	}
	if readiness == nil {
		t.Fatal("expected readiness server")
	}

	defer grpcServer.Stop()
	defer listener.Close()

	readinessCtx, cancelReadiness := context.WithCancel(context.Background())
	defer cancelReadiness()
	defer readiness.Stop()

	readiness.Start(readinessCtx)
	waitForReadiness(t, readiness, true)

	go func() {
		_ = grpcServer.Serve(listener)
	}()

	conn := newHealthTestClient(t, listener)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	response, err := grpc_health_v1.NewHealthClient(conn).Check(
		ctx,
		&grpc_health_v1.HealthCheckRequest{},
	)
	if err != nil {
		t.Fatalf("health check: %v", err)
	}

	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Fatalf("unexpected health status: %v", response.GetStatus())
	}
}

func TestNewGRPCServer_NotServingWhenNotReady(t *testing.T) {
	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	authHandler := handler.NewAuthHandler(nil, logger)

	grpcServer, listener, readiness, err := NewGRPCServer(
		config.AppConfig{
			GRPCPort: 0,
		},
		authHandler,
		logger,
		func(context.Context) error {
			return errors.New("database unavailable")
		},
	)
	if err != nil {
		t.Fatalf("create gRPC server: %v", err)
	}

	if readiness == nil {
		t.Fatal("expected readiness server")
	}

	defer grpcServer.Stop()
	defer listener.Close()

	readinessCtx, cancelReadiness := context.WithCancel(context.Background())
	defer cancelReadiness()
	defer readiness.Stop()

	readiness.Start(readinessCtx)
	waitForReadiness(t, readiness, false)

	go func() {
		_ = grpcServer.Serve(listener)
	}()

	conn := newHealthTestClient(t, listener)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	response, err := grpc_health_v1.NewHealthClient(conn).Check(
		ctx,
		&grpc_health_v1.HealthCheckRequest{},
	)
	if err != nil {
		t.Fatalf("health check: %v", err)
	}

	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_NOT_SERVING {
		t.Fatalf(
			"expected NOT_SERVING, got %v",
			response.GetStatus(),
		)
	}
}

func TestNewGRPCServer_ListenFailure(t *testing.T) {
	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	grpcServer, listener, readiness, err := NewGRPCServer(
		config.AppConfig{
			GRPCPort: -1,
		},
		nil,
		logger,
		func(context.Context) error {
			return nil
		},
	)

	if err == nil {
		t.Fatal("expected listen error")
	}
	if grpcServer != nil {
		t.Error("expected nil gRPC server")
	}
	if listener != nil {
		t.Error("expected nil listener")
	}
	if readiness != nil {
		t.Error("expected nil readiness server")
	}
}

func newHealthTestClient(
	t *testing.T,
	listener net.Listener,
) *grpc.ClientConn {
	t.Helper()

	tcpAddress := listener.Addr().(*net.TCPAddr)

	address := net.JoinHostPort(
		"127.0.0.1",
		strconv.Itoa(tcpAddress.Port),
	)

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("create gRPC client: %v", err)
	}

	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close gRPC client: %v", err)
		}
	})

	return conn
}
