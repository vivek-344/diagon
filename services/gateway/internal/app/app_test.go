package app

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/vivek-344/diagon/services/gateway/internal/config"
)

func TestNewAndClose(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			HTTPPort:        8080,
			MetricsPort:     9090,
			ShutdownTimeout: 2 * time.Second,
		},
		Auth: config.AuthConfig{
			GRPCAddress: "127.0.0.1:1",
		},
	}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	app, err := New(cfg, logger)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if app.httpServer == nil {
		t.Fatal("expected HTTP server")
	}

	if app.metricsServer == nil {
		t.Fatal("expected metrics server")
	}

	if err := app.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
}

func TestRun_ShutsDownOnContextCancellation(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			ShutdownTimeout: 2 * time.Second,
		},
	}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	httpServer := &http.Server{
		Addr:    "127.0.0.1:0",
		Handler: http.NewServeMux(),
	}

	metricsServer := &http.Server{
		Addr:    "127.0.0.1:0",
		Handler: http.NewServeMux(),
	}

	app := &App{
		cfg:           cfg,
		logger:        logger,
		httpServer:    httpServer,
		metricsServer: metricsServer,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := app.Run(ctx); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
}

func TestRun_ShutsDownPeerWhenServerFails(t *testing.T) {
	occupiedListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupiedListener.Close()

	peerListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	peerAddress := peerListener.Addr().String()
	_ = peerListener.Close()

	cfg := &config.Config{
		App: config.AppConfig{
			ShutdownTimeout: 2 * time.Second,
		},
	}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	app := &App{
		cfg:    cfg,
		logger: logger,
		httpServer: &http.Server{
			Addr:    occupiedListener.Addr().String(),
			Handler: http.NewServeMux(),
		},
		metricsServer: &http.Server{
			Addr:    peerAddress,
			Handler: http.NewServeMux(),
		},
	}

	err = app.Run(context.Background())
	if err == nil {
		t.Fatal("expected server startup error")
	}
}
