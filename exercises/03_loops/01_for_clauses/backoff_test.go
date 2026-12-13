package backoff

import (
	"slices"
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	got := Backoff(100*time.Millisecond, 4)
	want := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond}
	if !slices.Equal(got, want) {
		t.Errorf("Backoff(100ms, 4) = %v, want %v", got, want)
	}
	if got := Backoff(time.Second, 0); len(got) != 0 {
		t.Errorf("Backoff(1s, 0) = %v, want no delays", got)
	}
}

func TestHalvings(t *testing.T) {
	cases := map[int]int{1: 0, 2: 1, 8: 3, 9: 3, 1024: 10, 0: 0}
	for n, want := range cases {
		if got := Halvings(n); got != want {
			t.Errorf("Halvings(%d) = %d, want %d", n, got, want)
		}
	}
}
