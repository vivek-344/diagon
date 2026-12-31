package middleware

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/vivek-344/diagon/services/gateway/internal/apiresponse"
)

type rateWindow struct {
	count   int
	resetAt time.Time
}

// RateLimiter is a fixed-window limiter keyed by client IP. It is held in
// memory, so every gateway instance counts separately.
type RateLimiter struct {
	limit  int
	window time.Duration
	now    func() time.Time

	mu        sync.Mutex
	clients   map[string]rateWindow
	nextSweep time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  window,
		now:     time.Now,
		clients: make(map[string]rateWindow),
	}
}

func (l *RateLimiter) Limit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// X-Forwarded-For is ignored because clients can forge it.
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		allowed, retryAfter := l.allow(ip)
		if !allowed {
			w.Header().Set(
				"Retry-After",
				strconv.Itoa(int(retryAfter.Seconds())+1),
			)
			apiresponse.WriteError(
				w,
				http.StatusTooManyRequests,
				apiresponse.CodeRateLimited,
				"Too many requests. Try again later.",
				nil,
			)
			return
		}

		next(w, r)
	}
}

func (l *RateLimiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()

	// Drop expired entries so the map does not grow without bound.
	if now.After(l.nextSweep) {
		for client, entry := range l.clients {
			if !now.Before(entry.resetAt) {
				delete(l.clients, client)
			}
		}

		l.nextSweep = now.Add(l.window)
	}

	entry, ok := l.clients[key]
	if !ok || !now.Before(entry.resetAt) {
		entry = rateWindow{resetAt: now.Add(l.window)}
	}

	if entry.count >= l.limit {
		return false, entry.resetAt.Sub(now)
	}

	entry.count++
	l.clients[key] = entry

	return true, 0
}
