package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	authv1 "github.com/vivek-344/diagon/gen/auth/v1"
	"github.com/vivek-344/diagon/services/auth/internal/config"
	"github.com/vivek-344/diagon/services/auth/internal/handler"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func NewGRPCServer(
	cfg config.AppConfig,
	authHandler *handler.AuthHandler,
	logger *slog.Logger,
	checkReady func(context.Context) error,
) (*grpc.Server, net.Listener, *Readiness, error) {
	listener, err := net.Listen(
		"tcp",
		fmt.Sprintf(":%d", cfg.GRPCPort),
	)
	if err != nil {
		return nil, nil, nil, fmt.Errorf(
			"server: listen: %w",
			err,
		)
	}

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(
			otelgrpc.NewServerHandler(),
		),
		grpc.ChainUnaryInterceptor(
			requestIDUnaryInterceptor,
			loggingUnaryInterceptor(logger),
		),
	)

	readiness := NewReadiness(checkReady, logger)

	grpc_health_v1.RegisterHealthServer(
		grpcServer,
		readiness,
	)

	authv1.RegisterAuthServiceServer(
		grpcServer,
		authHandler,
	)

	if cfg.Env == config.EnvDevelopment {
		reflection.Register(grpcServer)
	}

	return grpcServer, listener, readiness, nil
}
