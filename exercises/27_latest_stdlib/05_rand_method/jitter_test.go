package jitter

import (
	"math/rand/v2"
	"testing"
	"time"
)

func TestBackoffIsRepeatableWithASeed(t *testing.T) {
	a := rand.New(rand.NewPCG(7, 42))
	b := rand.New(rand.NewPCG(7, 42))
	for i := range 20 {
		da := Backoff(a, time.Second, 500*time.Millisecond)
		db := Backoff(b, time.Second, 500*time.Millisecond)
		if da != db {
			t.Fatalf("attempt %d: %v and %v from identically seeded *rand.Rand values, want the same duration", i, da, db)
		}
		if da < time.Second || da >= 1500*time.Millisecond {
			t.Fatalf("attempt %d: Backoff = %v, want it in [1s, 1.5s)", i, da)
		}
	}
}
