package middleware

import (
	"net/http"
	"time"

	"github.com/vivek-344/diagon/services/gateway/internal/metrics"
)

func Metrics(
	m *metrics.Metrics,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			start := time.Now()

			recorder := &statusRecorder{
				ResponseWriter: w,
			}

			next.ServeHTTP(recorder, r)

			status := recorder.status
			if status == 0 {
				status = http.StatusOK
			}

			route := r.Pattern
			if route == "" {
				route = "unmatched"
			}

			m.ObserveHTTP(
				r.Method,
				route,
				status,
				time.Since(start),
			)
		})
	}
}
