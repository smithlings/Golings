// I AM NOT DONE

// Two ways to take settings. A config struct (http.Server, tls.Config)
// fits when callers set many fields at once or load them from a file, and
// its zero fields mean "default". Functional options fit when most callers
// want the defaults and new settings keep arriving. Each setting is a
// function that changes the value being built, and the constructor takes
// any number of them after its required parameters, so adding a setting
// never changes the constructor's signature.
//
// Most callers of New pass only a rate. Every one of them is forced to
// pick a burst too.
//
// Done when:
//
//   - A Limiter from New(5) allows 5 calls at once, and 5 more a second later.
//   - New(10, WithBurst(2)) allows 2 at once, and 1 more after 100ms.
//   - New(5, WithBurst(20)) allows 20 at once: a new Limiter starts full.
//   - An option is something that changes a Limiter, not a number.
package ratelimit

import "time"

// Limiter allows rate events per second, with bursts of up to burst.
type Limiter struct {
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

// New returns a Limiter that starts full.
func New(rate, burst int) *Limiter {
	return &Limiter{
		rate:   float64(rate),
		burst:  float64(burst),
		tokens: float64(burst),
		last:   time.Now(),
	}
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
