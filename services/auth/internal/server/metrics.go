package server

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/vivek-344/diagon/services/auth/internal/metrics"
)

// MetricsUnaryInterceptor records the count and duration of unary requests.
func MetricsUnaryInterceptor(
	m *metrics.Metrics,
) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()

		response, err := handler(ctx, req)

		m.ObserveGRPC(
			info.FullMethod,
			status.Code(err).String(),
			time.Since(start),
		)

		return response, err
	}
}
