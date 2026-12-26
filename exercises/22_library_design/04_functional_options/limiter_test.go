package ratelimit

import (
	"reflect"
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

// If this file does not compile, New does not yet take options.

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

// A list of plain numbers has no room for a second kind of setting.
func TestOptionIsNotANumber(t *testing.T) {
	switch option := reflect.TypeOf(WithBurst).Out(0); option.Kind() {
	case reflect.Int, reflect.Int64, reflect.Uint, reflect.Float64:
		t.Errorf("WithBurst returns %v, so New could not tell a burst from the next setting. Want something that changes the Limiter being built", option)
	}
}

func TestBurstAboveRate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got := allowed(New(5, WithBurst(20)), 30); got != 20 {
			t.Errorf("New(5, WithBurst(20)): %d of 30 calls allowed at once, want 20: a new Limiter starts with its whole burst", got)
		}
	})
}
