package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func newTestReadiness(
	checkReady func(context.Context) error,
) *Readiness {
	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	readiness := NewReadiness(checkReady, logger)
	readiness.interval = 10 * time.Millisecond
	readiness.timeout = 100 * time.Millisecond

	return readiness
}

func waitForReadiness(
	t *testing.T,
	readiness *Readiness,
	expected bool,
) {
	t.Helper()

	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()

	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()

	for {
		if readiness.IsReady() == expected {
			return
		}

		select {
		case <-deadline.C:
			t.Fatalf(
				"timed out waiting for readiness=%v; got %v",
				expected,
				readiness.IsReady(),
			)
		case <-ticker.C:
		}
	}
}

func TestReadiness_InitialState(t *testing.T) {
	readiness := newTestReadiness(
		func(context.Context) error {
			return nil
		},
	)

	if readiness.IsReady() {
		t.Fatal("expected initial readiness to be false")
	}

	if err := readiness.CheckReady(context.Background()); err == nil {
		t.Fatal("expected readiness check to fail before monitor starts")
	}

	response, err := readiness.Check(
		context.Background(),
		&grpc_health_v1.HealthCheckRequest{},
	)
	if err != nil {
		t.Fatalf("health check: %v", err)
	}

	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_NOT_SERVING {
		t.Fatalf("expected NOT_SERVING, got %v", response.GetStatus())
	}
}

func TestReadiness_StartSuccessfulCheck(t *testing.T) {
	readiness := newTestReadiness(
		func(context.Context) error {
			return nil
		},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer readiness.Stop()

	readiness.Start(ctx)
	waitForReadiness(t, readiness, true)

	if err := readiness.CheckReady(context.Background()); err != nil {
		t.Fatalf("expected readiness success: %v", err)
	}
}

func TestReadiness_StartFailedCheck(t *testing.T) {
	readiness := newTestReadiness(
		func(context.Context) error {
			return errors.New("database unavailable")
		},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer readiness.Stop()

	readiness.Start(ctx)
	waitForReadiness(t, readiness, false)

	if err := readiness.CheckReady(context.Background()); err == nil {
		t.Fatal("expected readiness failure")
	}
}

func TestReadiness_RecoversAfterFailure(t *testing.T) {
	var available atomic.Bool

	readiness := newTestReadiness(
		func(context.Context) error {
			if !available.Load() {
				return errors.New("dependency unavailable")
			}
			return nil
		},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer readiness.Stop()

	readiness.Start(ctx)
	waitForReadiness(t, readiness, false)

	available.Store(true)
	waitForReadiness(t, readiness, true)

	available.Store(false)
	waitForReadiness(t, readiness, false)
}

func TestReadiness_WatchReceivesStatusChanges(t *testing.T) {
	var available atomic.Bool

	readiness := newTestReadiness(
		func(context.Context) error {
			if !available.Load() {
				return errors.New("dependency unavailable")
			}
			return nil
		},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer readiness.Stop()

	readiness.Start(ctx)
	waitForReadiness(t, readiness, false)

	grpcServer := grpc.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, readiness)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	go func() {
		_ = grpcServer.Serve(listener)
	}()
	defer grpcServer.Stop()

	conn, err := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("create gRPC client: %v", err)
	}
	defer conn.Close()

	watchCtx, watchCancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer watchCancel()

	stream, err := grpc_health_v1.NewHealthClient(conn).Watch(
		watchCtx,
		&grpc_health_v1.HealthCheckRequest{},
	)
	if err != nil {
		t.Fatalf("start health watch: %v", err)
	}

	response, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive initial status: %v", err)
	}

	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_NOT_SERVING {
		t.Fatalf("expected initial NOT_SERVING, got %v", response.GetStatus())
	}

	available.Store(true)

	response, err = stream.Recv()
	if err != nil {
		t.Fatalf("receive serving status: %v", err)
	}

	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Fatalf("expected SERVING, got %v", response.GetStatus())
	}

	available.Store(false)

	response, err = stream.Recv()
	if err != nil {
		t.Fatalf("receive not-serving status: %v", err)
	}

	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_NOT_SERVING {
		t.Fatalf("expected NOT_SERVING, got %v", response.GetStatus())
	}
}

func TestReadiness_StopMarksNotServing(t *testing.T) {
	readiness := newTestReadiness(
		func(context.Context) error {
			return nil
		},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	readiness.Start(ctx)
	waitForReadiness(t, readiness, true)

	readiness.Stop()

	if readiness.IsReady() {
		t.Fatal("expected readiness to be false after Stop")
	}

	if err := readiness.CheckReady(context.Background()); err == nil {
		t.Fatal("expected CheckReady to fail after Stop")
	}
}

func TestReadiness_StartOnlyOnce(t *testing.T) {
	var calls atomic.Int32

	readiness := newTestReadiness(
		func(context.Context) error {
			calls.Add(1)
			return nil
		},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer readiness.Stop()

	readiness.Start(ctx)
	readiness.Start(ctx)

	waitForReadiness(t, readiness, true)

	time.Sleep(50 * time.Millisecond)

	// One monitor should run. With a 10ms interval, this is a generous
	// upper bound that still detects accidental duplicate monitors.
	if got := calls.Load(); got > 10 {
		t.Fatalf("unexpected readiness check count: %d", got)
	}
}
