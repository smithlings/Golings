package ratelimit

import (
	"cmp"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"time"
)

// Middleware rejects requests from clients that are over their limit. The
// zero value is not ready, because it has no Limiter; every other field
// may be left zero.
type Middleware struct {
	// Limiter holds the limits and the state of every client. Several
	// Middleware values may share one, to give routes a common budget.
	Limiter *Limiter

	// TrustedProxies lists the reverse proxies whose X-Forwarded-For
	// header is believed. Leave it empty when clients connect directly.
	TrustedProxies []netip.Prefix

	// Logger receives one line per rejected request and one per
	// unexpected error. Nil means slog.Default().
	Logger *slog.Logger
}

// Wrap returns a handler that runs next only for requests under the
// limit. Requests over it get 429 Too Many Requests and a Retry-After
// header in seconds.
func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := clientKey(r, m.TrustedProxies)
		err := m.Limiter.Take(key)
		switch {
		case err == nil:
			next.ServeHTTP(w, r)
		case errors.Is(err, ErrLimited):
			wait := m.Limiter.retryAfter(key)
			m.logger().LogAttrs(r.Context(), slog.LevelInfo, "rate limited",
				slog.String("key", key),
				slog.String("path", r.URL.Path),
				slog.Duration("retry_after", wait))
			w.Header().Set("Retry-After", retryAfterHeader(wait))
			http.Error(w, "too many requests", http.StatusTooManyRequests)
		default:
			// Take has no other errors today. A future version might, and
			// a client should not be told to slow down for our fault.
			m.logger().LogAttrs(r.Context(), slog.LevelError, "rate limiter failed",
				slog.String("key", key),
				slog.Any("err", err))
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	})
}

func (m *Middleware) logger() *slog.Logger {
	return cmp.Or(m.Logger, slog.Default())
}

// retryAfterHeader formats d as whole seconds, at least 1, so a client
// that obeys it never retries in a busy loop. A wait too long to matter
// is capped at an hour.
func retryAfterHeader(d time.Duration) string {
	secs := int64(min(d, time.Hour) / time.Second)
	return strconv.FormatInt(max(secs, 1), 10)
}
