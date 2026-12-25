// Wrong: tokens is set before the options run, so a bigger burst starts half empty.

package ratelimit

import "time"

// Limiter allows rate events per second, with bursts of up to burst.
type Limiter struct {
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

// Option changes a setting of a Limiter.
type Option func(*Limiter)

// WithBurst lets up to n events through at once. The default is the rate.
func WithBurst(n int) Option {
	return func(l *Limiter) { l.burst = float64(n) }
}

// New returns a Limiter that allows rate events per second and starts full.
func New(rate int, opts ...Option) *Limiter {
	l := &Limiter{rate: float64(rate), burst: float64(rate), tokens: float64(rate), last: time.Now()}
	for _, opt := range opts {
		opt(l)
	}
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
