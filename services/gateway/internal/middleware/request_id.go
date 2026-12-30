package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

type requestIDContextKey struct{}

const requestIDHeader = "X-Request-ID"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		requestID := r.Header.Get(requestIDHeader)

		if requestID == "" {
			requestID = newRequestID()
		}

		ctx := context.WithValue(
			r.Context(),
			requestIDContextKey{},
			requestID,
		)

		w.Header().Set(requestIDHeader, requestID)

		next.ServeHTTP(
			w,
			r.WithContext(ctx),
		)
	})
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(
		ctx,
		requestIDContextKey{},
		requestID,
	)
}

func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(
		requestIDContextKey{},
	).(string)

	return requestID
}

func newRequestID() string {
	var id [16]byte

	if _, err := rand.Read(id[:]); err != nil {
		return hex.EncodeToString(id[:])
	}

	return hex.EncodeToString(id[:])
}
