package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/vivek-344/diagon/services/auth/internal/config"
)

func newAppTestDependencies(
	t *testing.T,
	grpcPort int,
) (*App, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	redisServer := miniredis.RunT(t)

	redisClient := redis.NewClient(&redis.Options{
		Addr: redisServer.Addr(),
	})
	t.Cleanup(func() {
		redisClient.Close()
	})

	cfg := &config.Config{
		App: config.AppConfig{
			Name:            "auth-test",
			GRPCPort:        grpcPort,
			ShutdownTimeout: 3 * time.Second,
		},
		JWT: config.JWTConfig{
			SigningKey:      "test-signing-key-at-least-32-characters",
			AccessDuration:  15 * time.Minute,
			RefreshDuration: 7 * 24 * time.Hour,
		},
	}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	return New(cfg, logger, db, redisClient), mock
}

func freeTCPAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	address := listener.Addr().String()

	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	return address
}

func TestAppNew(t *testing.T) {
	a, _ := newAppTestDependencies(t, 0)

	if a == nil {
		t.Fatal("expected app")
	}

	if a.userRepository == nil {
		t.Error("expected user repository")
	}
	if a.refreshTokenRepository == nil {
		t.Error("expected refresh token repository")
	}
	if a.authService == nil {
		t.Error("expected auth service")
	}
	if a.authHandler == nil {
		t.Error("expected auth handler")
	}
	if a.registry == nil {
		t.Error("expected Prometheus registry")
	}
	if a.healthServer == nil {
		t.Error("expected health server")
	}
}

func TestAppRun_InitialReadinessFailure(t *testing.T) {
	db, mock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectPing().WillReturnError(
		errors.New("postgres unavailable"),
	)

	a := &App{
		db:     db,
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	err = a.Run(context.Background())

	if err == nil {
		t.Fatal("expected readiness error")
	}

	if !containsText(err.Error(), "initial readiness check") {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAppRun_GRPCListenFailure(t *testing.T) {
	a, mock := newAppTestDependencies(t, -1)

	mock.ExpectPing()

	err := a.Run(context.Background())

	if err == nil {
		t.Fatal("expected gRPC listener error")
	}

	if !containsText(err.Error(), "create grpc server") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAppRun_HealthServerFailure(t *testing.T) {
	a, mock := newAppTestDependencies(t, 0)

	mock.ExpectPing()

	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()

	a.healthServer.Addr = occupied.Addr().String()

	err = a.Run(context.Background())

	if err == nil {
		t.Fatal("expected health server startup error")
	}

	if !containsText(err.Error(), "server error") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAppRun_GracefulShutdown(t *testing.T) {
	a, mock := newAppTestDependencies(t, 0)

	mock.ExpectPing()

	a.healthServer.Addr = freeTCPAddress(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan error, 1)

	go func() {
		result <- a.Run(ctx)
	}()

	client := &http.Client{
		Timeout: 200 * time.Millisecond,
	}

	deadline := time.Now().Add(5 * time.Second)
	serverReady := false

	for time.Now().Before(deadline) {
		resp, err := client.Get(
			fmt.Sprintf("http://%s/health/live", a.healthServer.Addr),
		)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				serverReady = true
				break
			}
		}

		time.Sleep(25 * time.Millisecond)
	}

	if !serverReady {
		t.Fatal("health server did not start")
	}

	cancel()

	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("expected graceful shutdown, got: %v", err)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("app did not shut down")
	}
}

func containsText(value, substring string) bool {
	return len(value) >= len(substring) &&
		containsSubstring(value, substring)
}

func containsSubstring(value, substring string) bool {
	for i := 0; i+len(substring) <= len(value); i++ {
		if value[i:i+len(substring)] == substring {
			return true
		}
	}
	return false
}

func TestAppCheckReady(t *testing.T) {
	tests := []struct {
		name          string
		postgresError error
		redisDown     bool
		wantError     string
	}{
		{
			name: "all dependencies healthy",
		},
		{
			name:          "postgres unavailable",
			postgresError: errors.New("postgres unavailable"),
			wantError:     "postgres:",
		},
		{
			name:      "redis unavailable",
			redisDown: true,
			wantError: "redis:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(
				sqlmock.MonitorPingsOption(true),
			)
			if err != nil {
				t.Fatalf("create SQL mock: %v", err)
			}
			defer db.Close()

			redisServer := miniredis.RunT(t)

			redisClient := redis.NewClient(&redis.Options{
				Addr: redisServer.Addr(),
			})
			defer redisClient.Close()

			mock.ExpectPing().WillReturnError(tt.postgresError)

			if tt.redisDown {
				redisServer.Close()
			}

			a := &App{
				db:     db,
				redis:  redisClient,
				logger: slog.Default(),
			}

			err = a.CheckReady(context.Background())

			if tt.wantError == "" {
				if err != nil {
					t.Fatalf("expected readiness success, got: %v", err)
				}
			} else {
				if err == nil {
					t.Fatal("expected readiness failure")
				}

				if !contains(err.Error(), tt.wantError) {
					t.Fatalf(
						"expected error containing %q, got %q",
						tt.wantError,
						err.Error(),
					)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("SQL expectations: %v", err)
			}
		})
	}
}

func contains(value, substring string) bool {
	return len(value) >= len(substring) &&
		findSubstring(value, substring)
}

func findSubstring(value, substring string) bool {
	for i := 0; i+len(substring) <= len(value); i++ {
		if value[i:i+len(substring)] == substring {
			return true
		}
	}
	return false
}

func TestNew(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisServer.Addr(),
	})
	t.Cleanup(func() {
		redisClient.Close()
	})

	cfg := &config.Config{
		App: config.AppConfig{
			GRPCPort: 0,
		},
		JWT: config.JWTConfig{
			SigningKey:      "test-signing-key",
			AccessDuration:  15 * time.Minute,
			RefreshDuration: 7 * 24 * time.Hour,
		},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	app := New(cfg, logger, db, redisClient)

	if app == nil {
		t.Fatal("expected app, got nil")
	}

	if app.userRepository == nil {
		t.Error("expected user repository")
	}

	if app.refreshTokenRepository == nil {
		t.Error("expected refresh token repository")
	}

	if app.authService == nil {
		t.Error("expected auth service")
	}

	if app.authHandler == nil {
		t.Error("expected auth handler")
	}

	if app.registry == nil {
		t.Error("expected Prometheus registry")
	}

	if app.healthServer == nil {
		t.Error("expected health server")
	}
}
