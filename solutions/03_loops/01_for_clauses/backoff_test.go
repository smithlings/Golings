package backoff

import (
	"slices"
	"testing"
	"time"
)

const millis = time.Millisecond

func TestBackoff(t *testing.T) {
	for _, tt := range []struct {
		base, limit time.Duration
		attempts    int
		want        []time.Duration
	}{
		{100 * millis, time.Minute, 4, []time.Duration{100 * millis, 200 * millis, 400 * millis, 800 * millis}},
		{100 * millis, time.Second, 5, []time.Duration{100 * millis, 200 * millis, 400 * millis, 800 * millis, time.Second}},
		{5 * time.Second, time.Second, 2, []time.Duration{time.Second, time.Second}},
		{time.Second, time.Minute, 0, nil},
	} {
		if got := Backoff(tt.base, tt.limit, tt.attempts); !slices.Equal(got, tt.want) {
			t.Errorf("Backoff(%v, %v, %d) = %v, want %v", tt.base, tt.limit, tt.attempts, got, tt.want)
		}
	}
}

// Each delay is the double of the one before it, or the limit.
func TestBackoffForALongTime(t *testing.T) {
	const attempts = 100
	for _, tt := range []struct{ base, limit time.Duration }{
		{100 * millis, time.Minute},
		{time.Hour, 24 * time.Hour},
		{1, 24 * time.Hour},
		{millis, 24 * time.Hour},
		{1<<40 + 1, 24 * time.Hour}, // about 18 minutes; 24 doublings later the int64 holds 17ms
	} {
		delays := Backoff(tt.base, tt.limit, attempts)
		if len(delays) != attempts {
			t.Fatalf("got %d delays, want %d", len(delays), attempts)
		}
		want := min(tt.base, tt.limit)
		for i, got := range delays {
			if got != want {
				t.Errorf("Backoff(%v, %v, %d): delay number %d is %v, want %v", tt.base, tt.limit, attempts, i+1, got, want)
				break
			}
			want = min(want*2, tt.limit)
		}
	}
}

func TestHalvings(t *testing.T) {
	for _, tt := range []struct{ n, want int }{{-8, 0}, {0, 0}, {1, 0}, {2, 1}, {8, 3}, {9, 3}, {1024, 10}} {
		if got := Halvings(tt.n); got != tt.want {
			t.Errorf("Halvings(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}
