package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

const (
	readinessServiceName = ""

	defaultReadinessInterval = 5 * time.Second
	defaultReadinessTimeout  = 2 * time.Second
)

type Readiness struct {
	*health.Server

	checkReady func(context.Context) error
	logger     *slog.Logger
	interval   time.Duration
	timeout    time.Duration

	mu      sync.RWMutex
	ready   bool
	started bool
	cancel  context.CancelFunc
	done    chan struct{}
}

func NewReadiness(
	checkReady func(context.Context) error,
	logger *slog.Logger,
) *Readiness {
	if logger == nil {
		logger = slog.Default()
	}

	if checkReady == nil {
		checkReady = func(context.Context) error {
			return errors.New("readiness check is not configured")
		}
	}

	base := health.NewServer()
	base.SetServingStatus(
		readinessServiceName,
		grpc_health_v1.HealthCheckResponse_NOT_SERVING,
	)

	return &Readiness{
		Server:     base,
		checkReady: checkReady,
		logger:     logger,
		interval:   defaultReadinessInterval,
		timeout:    defaultReadinessTimeout,
		done:       make(chan struct{}),
	}
}

// Start starts the readiness monitor once.
func (r *Readiness) Start(parent context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.started {
		return
	}

	ctx, cancel := context.WithCancel(parent)
	r.cancel = cancel
	r.started = true

	go r.monitor(ctx)
}

// Stop cancels the readiness monitor and waits for it to exit.
// It is safe to call more than once.
func (r *Readiness) Stop() {
	r.mu.RLock()
	cancel := r.cancel
	done := r.done
	started := r.started
	r.mu.RUnlock()

	if !started {
		return
	}

	cancel()
	<-done
}

func (r *Readiness) monitor(ctx context.Context) {
	defer close(r.done)
	defer r.setReady(false)

	r.checkAndUpdate(ctx)

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.checkAndUpdate(ctx)
		}
	}
}

func (r *Readiness) checkAndUpdate(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, r.timeout)
	defer cancel()

	err := r.checkReady(ctx)
	if err != nil {
		r.logger.Warn(
			"auth readiness check failed",
			"error", err,
		)
	}

	r.setReady(err == nil)
}

func (r *Readiness) setReady(ready bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.ready == ready {
		return
	}

	r.ready = ready

	status := grpc_health_v1.HealthCheckResponse_NOT_SERVING
	if ready {
		status = grpc_health_v1.HealthCheckResponse_SERVING
	}

	// The embedded standard health server handles both Check and Watch.
	r.Server.SetServingStatus(readinessServiceName, status)

	r.logger.Info(
		"auth readiness status changed",
		"ready", ready,
	)
}

// CheckReady returns an error when the last monitored readiness check failed.
func (r *Readiness) CheckReady(context.Context) error {
	if !r.IsReady() {
		return fmt.Errorf("auth service is not ready")
	}

	return nil
}

// IsReady returns the latest monitored readiness state.
func (r *Readiness) IsReady() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.ready
}
