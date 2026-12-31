package telemetry

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type testSpanExporter struct{}

func (e *testSpanExporter) ExportSpans(
	_ context.Context,
	_ []sdktrace.ReadOnlySpan,
) error {
	return nil
}

func (e *testSpanExporter) Shutdown(
	_ context.Context,
) error {
	return nil
}

func TestNewTracerProvider(t *testing.T) {
	previousProvider := otel.GetTracerProvider()
	previousPropagator := otel.GetTextMapPropagator()

	t.Cleanup(func() {
		otel.SetTracerProvider(previousProvider)
		otel.SetTextMapPropagator(previousPropagator)
	})

	provider, err := newTracerProvider(
		context.Background(),
		"diagon-gateway-test",
		&testSpanExporter{},
	)
	if err != nil {
		t.Fatalf(
			"expected tracer provider creation to succeed: %v",
			err,
		)
	}

	if provider == nil {
		t.Fatal("expected tracer provider, got nil")
	}

	tracer := provider.Tracer("gateway-test")

	_, span := tracer.Start(
		context.Background(),
		"test-operation",
	)
	span.End()

	if err := provider.ForceFlush(context.Background()); err != nil {
		t.Fatalf("force flush failed: %v", err)
	}

	if err := provider.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}
}
