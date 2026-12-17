package ratelimit

import (
	"testing"
	"testing/synctest"
	"time"
)

// allowed counts how many of n calls to Allow succeed right now.
func allowed(l *Limiter, n int) int {
	ok := 0
	for range n {
		if l.Allow() {
			ok++
		}
	}
	return ok
}

// If this file does not compile, New does not yet take options. The usual
// shape is New(rate int, opts ...Option), where Option is a
// func(*Limiter) and WithBurst(n) returns one that sets the burst. New
// sets the defaults first and then applies each option in turn.

func TestDefaultBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(5)
		if got := allowed(l, 20); got != 5 {
			t.Errorf("New(5): %d of 20 calls allowed at once, want 5: burst defaults to rate", got)
		}
		time.Sleep(time.Second) // fake time inside synctest
		if got := allowed(l, 20); got != 5 {
			t.Errorf("New(5) after 1s: %d allowed, want 5", got)
		}
	})
}

func TestWithBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(10, WithBurst(2))
		if got := allowed(l, 20); got != 2 {
			t.Errorf("New(10, WithBurst(2)): %d allowed at once, want 2", got)
		}
		time.Sleep(100 * time.Millisecond)
		if got := allowed(l, 20); got != 1 {
			t.Errorf("after 100ms at 10/s: %d allowed, want 1", got)
		}
	})
}
