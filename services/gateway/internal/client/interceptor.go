package client

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vivek-344/diagon/services/gateway/internal/middleware"
)

const defaultCallTimeout = 5 * time.Second

// WithLogging applies a deadline to every unary call and logs failed calls.
func WithLogging(logger *slog.Logger) grpc.DialOption {
	return grpc.WithChainUnaryInterceptor(
		loggingUnaryInterceptor(logger, defaultCallTimeout),
	)
}

func loggingUnaryInterceptor(
	logger *slog.Logger,
	timeout time.Duration,
) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		start := time.Now()

		callCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		err := invoker(callCtx, method, req, reply, cc, opts...)
		if err == nil {
			return nil
		}

		traceID := ""
		spanContext := trace.SpanFromContext(ctx).SpanContext()
		if spanContext.IsValid() {
			traceID = spanContext.TraceID().String()
		}

		code := status.Code(err)

		attrs := []any{
			"method", method,
			"code", code.String(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", middleware.RequestIDFromContext(ctx),
			"trace_id", traceID,
			"error", status.Convert(err).Message(),
		}

		switch code {
		case codes.InvalidArgument,
			codes.Unauthenticated,
			codes.NotFound,
			codes.AlreadyExists,
			codes.Canceled:
			logger.Warn("grpc call rejected", attrs...)

		default:
			logger.Error("grpc call failed", attrs...)
		}

		return err
	}
}
