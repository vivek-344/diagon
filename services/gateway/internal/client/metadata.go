package client

import (
	"context"

	"google.golang.org/grpc/metadata"

	"github.com/vivek-344/diagon/services/gateway/internal/middleware"
)

func withRequestIDMetadata(ctx context.Context) context.Context {
	requestID := middleware.RequestIDFromContext(ctx)

	if requestID == "" {
		return ctx
	}

	return metadata.AppendToOutgoingContext(
		ctx,
		"x-request-id",
		requestID,
	)
}
