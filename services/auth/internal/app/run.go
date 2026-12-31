package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/vivek-344/diagon/services/auth/internal/server"
)

func (a *App) Run(ctx context.Context) error {
	if err := a.CheckReady(ctx); err != nil {
		return fmt.Errorf(
			"app: initial readiness check: %w",
			err,
		)
	}

	grpcServer, listener, readiness, err := server.NewGRPCServer(
		a.cfg.App,
		a.authHandler,
		a.logger,
		a.CheckReady,
		a.grpcOptions...,
	)
	if err != nil {
		return fmt.Errorf("app: create grpc server: %w", err)
	}

	a.readiness = readiness

	readinessCtx, cancelReadiness := context.WithCancel(ctx)
	readiness.Start(readinessCtx)

	serverErrors := make(chan error, 2)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		a.logger.Info(
			"auth grpc server listening",
			"address", listener.Addr().String(),
		)

		if err := grpcServer.Serve(listener); err != nil {
			serverErrors <- fmt.Errorf("grpc server: %w", err)
		}
	}()

	go func() {
		defer wg.Done()

		a.logger.Info(
			"auth health server listening",
			"address", a.healthServer.Addr,
		)

		if err := a.healthServer.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- fmt.Errorf("health server: %w", err)
		}
	}()

	var runErr error

	select {
	case err := <-serverErrors:
		runErr = fmt.Errorf("app: server error: %w", err)

	case <-ctx.Done():
		a.logger.Info("shutting down auth service")
	}

	// Stop readiness before shutting down its dependencies or servers.
	cancelReadiness()
	readiness.Stop()

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		a.cfg.App.ShutdownTimeout,
	)
	defer cancelShutdown()

	var shutdownErrors []error

	// Stop the HTTP health/metrics server.
	if err := a.healthServer.Shutdown(shutdownCtx); err != nil {
		shutdownErrors = append(
			shutdownErrors,
			fmt.Errorf("shutdown health server: %w", err),
		)

		if closeErr := a.healthServer.Close(); closeErr != nil &&
			!errors.Is(closeErr, http.ErrServerClosed) {
			shutdownErrors = append(
				shutdownErrors,
				fmt.Errorf("force close health server: %w", closeErr),
			)
		}
	}

	// Gracefully stop gRPC, but force-stop it if the timeout expires.
	grpcStopDone := make(chan struct{})

	go func() {
		grpcServer.GracefulStop()
		close(grpcStopDone)
	}()

	select {
	case <-grpcStopDone:
	case <-shutdownCtx.Done():
		grpcServer.Stop()
		<-grpcStopDone

		shutdownErrors = append(
			shutdownErrors,
			fmt.Errorf("grpc graceful shutdown: %w", shutdownCtx.Err()),
		)
	}

	_ = listener.Close()

	// Wait for both Serve goroutines to exit.
	wg.Wait()

	if err := errors.Join(shutdownErrors...); err != nil {
		runErr = errors.Join(runErr, err)
	}

	if runErr == nil {
		a.logger.Info("auth service shutdown complete")
	}

	return runErr
}
