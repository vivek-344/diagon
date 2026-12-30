package telemetry

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestNewTracerProvider(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	provider, err := NewTracerProvider(
		ctx,
		"diagon-auth-test",
		"127.0.0.1:4317",
	)
	if err != nil {
		t.Fatalf("create tracer provider: %v", err)
	}
	if provider == nil {
		t.Fatal("expected tracer provider")
	}

	if err := provider.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown tracer provider: %v", err)
	}
}

func TestNewTracerProvider_ExporterFailure(t *testing.T) {
	original := newTraceExporter
	t.Cleanup(func() {
		newTraceExporter = original
	})

	newTraceExporter = func(
		context.Context,
		string,
	) (sdktrace.SpanExporter, error) {
		return nil, errors.New("exporter unavailable")
	}

	provider, err := NewTracerProvider(
		context.Background(),
		"auth-test",
		"localhost:4317",
	)

	if err == nil {
		t.Fatal("expected exporter initialization error")
	}
	if provider != nil {
		t.Fatal("expected nil provider")
	}
	if !strings.Contains(err.Error(), "create exporter") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewTracerProvider_ResourceFailure(t *testing.T) {
	originalExporter := newTraceExporter
	originalResource := newTelemetryResource

	t.Cleanup(func() {
		newTraceExporter = originalExporter
		newTelemetryResource = originalResource
	})

	newTraceExporter = func(
		context.Context,
		string,
	) (sdktrace.SpanExporter, error) {
		return &testSpanExporter{}, nil
	}

	newTelemetryResource = func(
		context.Context,
		...resource.Option,
	) (*resource.Resource, error) {
		return nil, errors.New("resource unavailable")
	}

	provider, err := NewTracerProvider(
		context.Background(),
		"auth-test",
		"localhost:4317",
	)

	if err == nil {
		t.Fatal("expected resource initialization error")
	}
	if provider != nil {
		t.Fatal("expected nil provider")
	}
	if !strings.Contains(err.Error(), "create resource") {
		t.Fatalf("unexpected error: %v", err)
	}
}

type testSpanExporter struct{}

func (e *testSpanExporter) ExportSpans(
	context.Context,
	[]sdktrace.ReadOnlySpan,
) error {
	return nil
}

func (e *testSpanExporter) Shutdown(context.Context) error {
	return nil
}
