package server

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type requestIDContextKey struct{}

func requestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(
		requestIDContextKey{},
	).(string)

	return requestID
}

func requestIDUnaryInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	requestID := ""

	if md, ok := metadata.FromIncomingContext(ctx); ok {
		values := md.Get("x-request-id")

		if len(values) > 0 {
			requestID = values[0]
		}
	}

	if requestID != "" {
		ctx = context.WithValue(
			ctx,
			requestIDContextKey{},
			requestID,
		)
	}

	return handler(ctx, req)
}
