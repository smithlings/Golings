// Wrong: the variadic parameter is only an optional burst, so the next setting changes New.

package ratelimit

import "time"

// Limiter allows rate events per second, with bursts of up to burst.
type Limiter struct {
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

// WithBurst lets up to n events through at once. The default is the rate.
func WithBurst(n int) int { return n }

// New returns a Limiter that allows rate events per second and starts full.
func New(rate int, bursts ...int) *Limiter {
	l := &Limiter{rate: float64(rate), burst: float64(rate), last: time.Now()}
	if len(bursts) > 0 {
		l.burst = float64(bursts[0])
	}
	l.tokens = l.burst
	return l
}

// Allow reports whether one event may happen now, and uses up a token if so.
func (l *Limiter) Allow() bool {
	now := time.Now()
	l.tokens = min(l.burst, l.tokens+now.Sub(l.last).Seconds()*l.rate)
	l.last = now
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}
