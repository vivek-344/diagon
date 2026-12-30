package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestNew(t *testing.T) {
	m := New()

	if m == nil {
		t.Fatal("expected metrics")
	}
	if m.HTTPRequestsTotal == nil {
		t.Fatal("expected request counter")
	}
	if m.HTTPRequestDuration == nil {
		t.Fatal("expected duration histogram")
	}
}

func TestRegister(t *testing.T) {
	m := New()
	registry := prometheus.NewRegistry()

	if err := m.Register(registry); err != nil {
		t.Fatalf("register metrics: %v", err)
	}

	if err := m.Register(registry); err == nil {
		t.Fatal("expected duplicate registration error")
	}
}

func TestObserveHTTP(t *testing.T) {
	m := New()

	m.ObserveHTTP(
		"GET",
		"/health",
		200,
		100*time.Millisecond,
	)

	got := testutil.ToFloat64(
		m.HTTPRequestsTotal.WithLabelValues(
			"GET",
			"/health",
			"200",
		),
	)

	if got != 1 {
		t.Fatalf("request count = %v, want 1", got)
	}
}
