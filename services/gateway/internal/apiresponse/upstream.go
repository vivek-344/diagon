package apiresponse

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// WriteUpstreamError writes the response for a failed call to a backend
// service that the caller has no more specific mapping for.
func WriteUpstreamError(w http.ResponseWriter, err error) {
	switch status.Code(err) {
	case codes.Unavailable:
		WriteError(
			w,
			http.StatusServiceUnavailable,
			CodeServiceUnavailable,
			"The service is temporarily unavailable.",
			nil,
		)

	case codes.DeadlineExceeded:
		WriteError(
			w,
			http.StatusGatewayTimeout,
			CodeUpstreamTimeout,
			"The service took too long to respond.",
			nil,
		)

	default:
		WriteError(
			w,
			http.StatusInternalServerError,
			CodeInternalError,
			"An unexpected error occurred.",
			nil,
		)
	}
}
