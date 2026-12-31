package telemetry

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestNewTracerProvider(t *testing.T) {
	originalExporter := newTraceExporter

	previousProvider := otel.GetTracerProvider()
	previousPropagator := otel.GetTextMapPropagator()

	t.Cleanup(func() {
		newTraceExporter = originalExporter
		otel.SetTracerProvider(previousProvider)
		otel.SetTextMapPropagator(previousPropagator)
	})

	newTraceExporter = func(
		context.Context,
		string,
	) (sdktrace.SpanExporter, error) {
		return &testSpanExporter{}, nil
	}

	provider, err := NewTracerProvider(
		context.Background(),
		"diagon-auth-test",
		"localhost:4317",
	)
	if err != nil {
		t.Fatalf("create tracer provider: %v", err)
	}

	if provider == nil {
		t.Fatal("expected tracer provider")
	}

	tracer := provider.Tracer("auth-test")

	_, span := tracer.Start(
		context.Background(),
		"test-operation",
	)
	span.End()

	if err := provider.ForceFlush(context.Background()); err != nil {
		t.Fatalf("force flush tracer provider: %v", err)
	}

	if err := provider.Shutdown(context.Background()); err != nil {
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
