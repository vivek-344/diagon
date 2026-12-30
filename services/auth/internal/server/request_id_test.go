package server

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestRequestIDUnaryInterceptor(t *testing.T) {
	tests := []struct {
		name        string
		metadata    metadata.MD
		wantRequest string
	}{
		{
			name: "request ID present",
			metadata: metadata.Pairs(
				"x-request-id",
				"request-123",
			),
			wantRequest: "request-123",
		},
		{
			name:        "request ID missing",
			metadata:    metadata.MD{},
			wantRequest: "",
		},
		{
			name: "multiple request IDs",
			metadata: metadata.Pairs(
				"x-request-id",
				"request-123",
				"x-request-id",
				"request-456",
			),
			wantRequest: "request-123",
		},
		{
			name: "empty request ID",
			metadata: metadata.Pairs(
				"x-request-id",
				"",
			),
			wantRequest: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := metadata.NewIncomingContext(
				context.Background(),
				tt.metadata,
			)

			_, err := requestIDUnaryInterceptor(
				ctx,
				nil,
				&grpc.UnaryServerInfo{
					FullMethod: "/auth.v1.AuthService/Login",
				},
				func(
					ctx context.Context,
					req interface{},
				) (interface{}, error) {
					got := requestIDFromContext(ctx)

					if got != tt.wantRequest {
						t.Errorf(
							"expected request ID %q, got %q",
							tt.wantRequest,
							got,
						)
					}

					return nil, nil
				},
			)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestRequestIDFromContext_WithoutRequestID(t *testing.T) {
	got := requestIDFromContext(context.Background())

	if got != "" {
		t.Fatalf("expected empty request ID, got %q", got)
	}
}
