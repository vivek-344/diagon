package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestLoggingUnaryInterceptor(t *testing.T) {
	tests := []struct {
		name         string
		handlerError error
		wantCode     string
		wantMessage  string
		wantLevel    string
		wantOutcome  string
		wantError    string
	}{
		{
			name:        "successful request",
			wantCode:    codes.OK.String(),
			wantMessage: "grpc request completed",
			wantLevel:   "INFO",
			wantOutcome: "success",
		},
		{
			name:         "invalid argument",
			handlerError: status.Error(codes.InvalidArgument, "invalid input"),
			wantCode:     codes.InvalidArgument.String(),
			wantMessage:  "grpc request rejected",
			wantLevel:    "WARN",
			wantOutcome:  "rejected",
			wantError:    "invalid input",
		},
		{
			name:         "unauthenticated request",
			handlerError: status.Error(codes.Unauthenticated, "authentication required"),
			wantCode:     codes.Unauthenticated.String(),
			wantMessage:  "grpc request rejected",
			wantLevel:    "WARN",
			wantOutcome:  "rejected",
			wantError:    "authentication required",
		},
		{
			name:         "permission denied",
			handlerError: status.Error(codes.PermissionDenied, "permission denied"),
			wantCode:     codes.PermissionDenied.String(),
			wantMessage:  "grpc request rejected",
			wantLevel:    "WARN",
			wantOutcome:  "rejected",
			wantError:    "permission denied",
		},
		{
			name:         "not found",
			handlerError: status.Error(codes.NotFound, "resource not found"),
			wantCode:     codes.NotFound.String(),
			wantMessage:  "grpc request rejected",
			wantLevel:    "WARN",
			wantOutcome:  "rejected",
			wantError:    "resource not found",
		},
		{
			name:         "already exists",
			handlerError: status.Error(codes.AlreadyExists, "resource already exists"),
			wantCode:     codes.AlreadyExists.String(),
			wantMessage:  "grpc request rejected",
			wantLevel:    "WARN",
			wantOutcome:  "rejected",
			wantError:    "resource already exists",
		},
		{
			name:         "failed precondition",
			handlerError: status.Error(codes.FailedPrecondition, "operation not allowed"),
			wantCode:     codes.FailedPrecondition.String(),
			wantMessage:  "grpc request rejected",
			wantLevel:    "WARN",
			wantOutcome:  "rejected",
			wantError:    "operation not allowed",
		},
		{
			name:         "resource exhausted",
			handlerError: status.Error(codes.ResourceExhausted, "rate limit exceeded"),
			wantCode:     codes.ResourceExhausted.String(),
			wantMessage:  "grpc request rejected",
			wantLevel:    "WARN",
			wantOutcome:  "rejected",
			wantError:    "rate limit exceeded",
		},
		{
			name:         "cancelled request",
			handlerError: status.Error(codes.Canceled, "request cancelled"),
			wantCode:     codes.Canceled.String(),
			wantMessage:  "grpc request interrupted",
			wantLevel:    "WARN",
			wantOutcome:  "interrupted",
			wantError:    "request cancelled",
		},
		{
			name:         "deadline exceeded",
			handlerError: status.Error(codes.DeadlineExceeded, "request deadline exceeded"),
			wantCode:     codes.DeadlineExceeded.String(),
			wantMessage:  "grpc request interrupted",
			wantLevel:    "WARN",
			wantOutcome:  "interrupted",
			wantError:    "request deadline exceeded",
		},
		{
			name:         "internal server error",
			handlerError: status.Error(codes.Internal, "database operation failed"),
			wantCode:     codes.Internal.String(),
			wantMessage:  "grpc request failed",
			wantLevel:    "ERROR",
			wantOutcome:  "failure",
			wantError:    "database operation failed",
		},
		{
			name:         "unknown server error",
			handlerError: errors.New("unexpected failure"),
			wantCode:     codes.Unknown.String(),
			wantMessage:  "grpc request failed",
			wantLevel:    "ERROR",
			wantOutcome:  "failure",
			wantError:    "unexpected failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer

			logger := slog.New(
				slog.NewJSONHandler(&output, nil),
			).With("service", "diagon-auth")

			interceptor := loggingUnaryInterceptor(logger)

			ctx := context.WithValue(
				context.Background(),
				requestIDContextKey{},
				"request-123",
			)

			expectedResponse := "test response"

			response, err := interceptor(
				ctx,
				nil,
				&grpc.UnaryServerInfo{
					FullMethod: "/auth.v1.AuthService/Login",
				},
				func(
					context.Context,
					interface{},
				) (interface{}, error) {
					return expectedResponse, tt.handlerError
				},
			)

			if !errors.Is(err, tt.handlerError) {
				if err == nil && tt.handlerError == nil {
					// Both errors are nil.
				} else {
					t.Fatalf(
						"expected error %v, got %v",
						tt.handlerError,
						err,
					)
				}
			}

			if tt.handlerError == nil && response != expectedResponse {
				t.Fatalf(
					"expected response %q, got %v",
					expectedResponse,
					response,
				)
			}

			var logEntry map[string]interface{}

			if err := json.Unmarshal(output.Bytes(), &logEntry); err != nil {
				t.Fatalf(
					"decode log output: %v; output: %s",
					err,
					output.String(),
				)
			}

			assertLogField(t, logEntry, "msg", tt.wantMessage)
			assertLogField(t, logEntry, "level", tt.wantLevel)
			assertLogField(t, logEntry, "service", "diagon-auth")
			assertLogField(t, logEntry, "method", "/auth.v1.AuthService/Login")
			assertLogField(t, logEntry, "code", tt.wantCode)
			assertLogField(t, logEntry, "outcome", tt.wantOutcome)
			assertLogField(t, logEntry, "request_id", "request-123")

			if tt.wantError != "" {
				assertLogField(t, logEntry, "error", tt.wantError)
			}

			if _, ok := logEntry["duration_ms"]; !ok {
				t.Error("expected duration_ms field")
			}

			if _, ok := logEntry["trace_id"]; !ok {
				t.Error("expected trace_id field")
			}

			if _, ok := logEntry["span_id"]; !ok {
				t.Error("expected span_id field")
			}
		})
	}
}

func TestLoggingUnaryInterceptor_IncludesTraceID(t *testing.T) {
	var output bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&output, nil),
	)

	traceID, err := trace.TraceIDFromHex(
		"0123456789abcdef0123456789abcdef",
	)
	if err != nil {
		t.Fatal(err)
	}

	spanID, err := trace.SpanIDFromHex(
		"0123456789abcdef",
	)
	if err != nil {
		t.Fatal(err)
	}

	spanContext := trace.NewSpanContext(
		trace.SpanContextConfig{
			TraceID:    traceID,
			SpanID:     spanID,
			TraceFlags: trace.FlagsSampled,
		},
	)

	ctx := trace.ContextWithSpanContext(
		context.Background(),
		spanContext,
	)

	interceptor := loggingUnaryInterceptor(logger)

	_, err = interceptor(
		ctx,
		nil,
		&grpc.UnaryServerInfo{
			FullMethod: "/auth.v1.AuthService/Login",
		},
		func(
			context.Context,
			interface{},
		) (interface{}, error) {
			return nil, nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected interceptor error: %v", err)
	}

	var logEntry map[string]interface{}

	if err := json.Unmarshal(output.Bytes(), &logEntry); err != nil {
		t.Fatalf("decode log output: %v", err)
	}

	assertLogField(t, logEntry, "trace_id", traceID.String())
	assertLogField(t, logEntry, "span_id", spanID.String())
}

func TestLoggingUnaryInterceptor_EmptyRequestID(t *testing.T) {
	var output bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&output, nil),
	)

	interceptor := loggingUnaryInterceptor(logger)

	_, err := interceptor(
		context.Background(),
		nil,
		&grpc.UnaryServerInfo{
			FullMethod: "/auth.v1.AuthService/Login",
		},
		func(
			context.Context,
			interface{},
		) (interface{}, error) {
			return nil, nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected interceptor error: %v", err)
	}

	var logEntry map[string]interface{}

	if err := json.Unmarshal(output.Bytes(), &logEntry); err != nil {
		t.Fatalf("decode log output: %v", err)
	}

	if got := logEntry["request_id"]; got != "" {
		t.Errorf("expected empty request ID, got %v", got)
	}
}

func TestLoggingUnaryInterceptor_DoesNotLogRequestPayload(t *testing.T) {
	var output bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&output, nil),
	)

	interceptor := loggingUnaryInterceptor(logger)

	ctx := context.WithValue(
		context.Background(),
		requestIDContextKey{},
		"request-123",
	)

	_, err := interceptor(
		ctx,
		map[string]string{
			"password": "sensitive-password",
		},
		&grpc.UnaryServerInfo{
			FullMethod: "/auth.v1.AuthService/Login",
		},
		func(
			context.Context,
			interface{},
		) (interface{}, error) {
			return nil, nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected interceptor error: %v", err)
	}

	if strings.Contains(output.String(), "sensitive-password") {
		t.Error("log output contains sensitive request payload")
	}
}

func assertLogField(
	t *testing.T,
	entry map[string]interface{},
	key string,
	want string,
) {
	t.Helper()

	got, ok := entry[key]
	if !ok {
		t.Fatalf("expected log field %q to exist", key)
	}

	if got != want {
		t.Errorf(
			"expected log field %q to be %q, got %v",
			key,
			want,
			got,
		)
	}
}
