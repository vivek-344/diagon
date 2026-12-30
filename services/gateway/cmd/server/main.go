package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vivek-344/diagon/services/gateway/internal/app"
	"github.com/vivek-344/diagon/services/gateway/internal/config"
	"github.com/vivek-344/diagon/services/gateway/internal/logging"
	"github.com/vivek-344/diagon/services/gateway/internal/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "gateway service failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger, err := logging.New(cfg.App.LogLevel)
	if err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}

	logger = logger.With(
		"service", cfg.App.Name,
		"version", cfg.App.Version,
		"env", cfg.App.Env,
	)

	shutdownTelemetry := func(context.Context) error {
		return nil
	}

	if cfg.Telemetry.Enabled {
		initCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)

		tp, err := telemetry.NewTracerProvider(
			initCtx,
			cfg.Telemetry.Service,
			cfg.Telemetry.Endpoint,
		)

		cancel()

		if err != nil {
			return fmt.Errorf("initialize telemetry: %w", err)
		}

		logger.Info(
			"opentelemetry initialized",
			"endpoint", cfg.Telemetry.Endpoint,
		)

		shutdownTelemetry = tp.Shutdown
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := shutdownTelemetry(shutdownCtx); err != nil {
			logger.Error(
				"failed to shutdown telemetry",
				"error", err,
			)
		}
	}()

	a, err := app.New(cfg, logger)
	if err != nil {
		return fmt.Errorf("create gateway app: %w", err)
	}
	defer a.Close()
	logger.Info("gateway application initialized")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := a.Run(ctx); err != nil {
		return fmt.Errorf("run gateway service: %w", err)
	}

	return nil
}
