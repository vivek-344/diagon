package telemetry

import (
	"context"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
)

func TestNewTracerProvider(t *testing.T) {
	previousProvider := otel.GetTracerProvider()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	provider, err := NewTracerProvider(
		ctx,
		"diagon-gateway-test",
		"localhost:4317",
	)
	if err != nil {
		t.Fatalf("expected tracer provider creation to succeed: %v", err)
	}

	if provider == nil {
		t.Fatal("expected tracer provider, got nil")
	}

	tracer := provider.Tracer("gateway-test")
	_, span := tracer.Start(ctx, "test-operation")
	span.End()

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer shutdownCancel()

	if err := provider.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	otel.SetTracerProvider(previousProvider)
}
