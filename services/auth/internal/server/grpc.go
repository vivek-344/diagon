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
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func NewGRPCServer(
	cfg config.AppConfig,
	authHandler *handler.AuthHandler,
	logger *slog.Logger,
	checkReady func(context.Context) error,
	opts ...grpc.ServerOption,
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

	// Caller interceptors run first, so they observe the final status.
	serverOptions := append(
		opts,
		grpc.StatsHandler(
			otelgrpc.NewServerHandler(),
		),
		grpc.ChainUnaryInterceptor(
			requestIDUnaryInterceptor,
			loggingUnaryInterceptor(logger),
			recoveryUnaryInterceptor(logger),
		),
	)

	if cfg.GRPCTLSCertFile != "" {
		creds, err := credentials.NewServerTLSFromFile(
			cfg.GRPCTLSCertFile,
			cfg.GRPCTLSKeyFile,
		)
		if err != nil {
			_ = listener.Close()

			return nil, nil, nil, fmt.Errorf(
				"server: load tls credentials: %w",
				err,
			)
		}

		serverOptions = append(serverOptions, grpc.Creds(creds))
	} else {
		logger.Warn("grpc tls is disabled")
	}

	grpcServer := grpc.NewServer(serverOptions...)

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
