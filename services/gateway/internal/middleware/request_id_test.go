package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

func TestRequestID_PreservesIncomingID(t *testing.T) {
	handler := RequestID(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		id := RequestIDFromContext(r.Context())
		if id != "request-123" {
			t.Fatalf("unexpected request ID: %q", id)
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "request-123")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != "request-123" {
		t.Fatalf("response request ID = %q", got)
	}
}

func TestRequestID_GeneratesID(t *testing.T) {
	var requestID string

	handler := RequestID(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		requestID = RequestIDFromContext(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if requestID == "" {
		t.Fatal("expected generated request ID")
	}

	if !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(requestID) {
		t.Fatalf("invalid request ID format: %q", requestID)
	}

	if rec.Header().Get("X-Request-ID") != requestID {
		t.Fatal("response request ID does not match context")
	}
}

func TestRequestIDFromContext_Empty(t *testing.T) {
	if got := RequestIDFromContext(httptest.NewRequest(
		http.MethodGet, "/", nil,
	).Context()); got != "" {
		t.Fatalf("expected empty request ID, got %q", got)
	}
}

func TestNewRequestID_Unique(t *testing.T) {
	first := newRequestID()
	second := newRequestID()

	if first == second {
		t.Fatal("expected unique request IDs")
	}
}

func TestWithRequestID(t *testing.T) {
	ctx := WithRequestID(
		context.Background(),
		"test-request-id",
	)

	got := RequestIDFromContext(ctx)

	if got != "test-request-id" {
		t.Fatalf(
			"expected test-request-id, got %q",
			got,
		)
	}
}
