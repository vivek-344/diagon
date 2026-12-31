package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Now()
	limiter := NewRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return now }

	handler := limiter.Limit(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	call := func() int {
		recorder := httptest.NewRecorder()
		handler(recorder, httptest.NewRequest(http.MethodPost, "/", nil))

		return recorder.Code
	}

	for _, want := range []int{200, 200, 429} {
		if got := call(); got != want {
			t.Fatalf("status = %d, want %d", got, want)
		}
	}

	now = now.Add(time.Minute)

	if got := call(); got != http.StatusOK {
		t.Fatalf("status after reset = %d, want 200", got)
	}
}
