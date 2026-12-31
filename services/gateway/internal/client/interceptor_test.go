package client

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestLoggingUnaryInterceptor(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))

	invoker := func(
		ctx context.Context,
		_ string,
		_, _ any,
		_ *grpc.ClientConn,
		_ ...grpc.CallOption,
	) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("expected a deadline")
		}

		return status.Error(codes.Unavailable, "auth down")
	}

	err := loggingUnaryInterceptor(logger, time.Second)(
		context.Background(), "/test", nil, nil, nil, invoker,
	)

	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %s, want Unavailable", status.Code(err))
	}

	if !strings.Contains(output.String(), "grpc call failed") {
		t.Fatalf("missing log entry: %s", output.String())
	}
}
