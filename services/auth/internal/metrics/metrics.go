package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	GRPCRequestsTotal *prometheus.CounterVec

	GRPCRequestDuration *prometheus.HistogramVec
}

func New() *Metrics {
	return &Metrics{
		GRPCRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "grpc_requests_total",
				Help: "Total number of gRPC requests.",
			},
			[]string{
				"method",
				"code",
			},
		),

		GRPCRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name: "grpc_request_duration_seconds",
				Help: "gRPC request duration in seconds.",
			},
			[]string{
				"method",
			},
		),
	}
}

func (m *Metrics) Register(
	registry *prometheus.Registry,
) error {
	if err := registry.Register(
		m.GRPCRequestsTotal,
	); err != nil {
		return err
	}

	return registry.Register(
		m.GRPCRequestDuration,
	)
}

func (m *Metrics) ObserveGRPC(
	method string,
	code string,
	duration time.Duration,
) {
	m.GRPCRequestsTotal.WithLabelValues(
		method,
		code,
	).Inc()

	m.GRPCRequestDuration.WithLabelValues(
		method,
	).Observe(duration.Seconds())
}
