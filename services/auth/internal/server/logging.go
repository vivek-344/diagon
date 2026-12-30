package server

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func loggingUnaryInterceptor(
	logger *slog.Logger,
) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		spanContext := trace.SpanFromContext(ctx).SpanContext()

		traceID := ""
		spanID := ""

		if spanContext.IsValid() {
			traceID = spanContext.TraceID().String()
			spanID = spanContext.SpanID().String()
		}

		response, err := handler(ctx, req)

		duration := time.Since(start)
		code := status.Code(err)

		attrs := []any{
			"method", info.FullMethod,
			"code", code.String(),
			"duration_ms", duration.Milliseconds(),
			"request_id", requestIDFromContext(ctx),
			"trace_id", traceID,
			"span_id", spanID,
		}

		switch code {
		case codes.OK:
			logger.Info(
				"grpc request completed",
				append(attrs,
					"outcome", "success",
				)...,
			)

		case codes.InvalidArgument,
			codes.Unauthenticated,
			codes.PermissionDenied,
			codes.NotFound,
			codes.AlreadyExists,
			codes.FailedPrecondition,
			codes.ResourceExhausted:
			logger.Warn(
				"grpc request rejected",
				append(attrs,
					"outcome", "rejected",
					"error", status.Convert(err).Message(),
				)...,
			)

		case codes.Canceled,
			codes.DeadlineExceeded:
			logger.Warn(
				"grpc request interrupted",
				append(attrs,
					"outcome", "interrupted",
					"error", status.Convert(err).Message(),
				)...,
			)

		default:
			logger.Error(
				"grpc request failed",
				append(attrs,
					"outcome", "failure",
					"error", status.Convert(err).Message(),
				)...,
			)
		}

		return response, err
	}
}
