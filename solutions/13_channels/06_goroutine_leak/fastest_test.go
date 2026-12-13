package goroutineleak

import (
	"testing"
	"testing/synctest"
	"time"
)

// synctest.Test fails if goroutines started in the bubble are still
// blocked when the test function returns, which is what a leak looks like.

func TestFastestDoesNotLeak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		latency := map[string]time.Duration{
			"eu.mirror.example": 80 * time.Millisecond,
			"us.mirror.example": 20 * time.Millisecond,
			"ap.mirror.example": 150 * time.Millisecond,
		}
		got := Fastest([]string{"eu.mirror.example", "us.mirror.example", "ap.mirror.example"},
			func(mirror string) string {
				time.Sleep(latency[mirror])
				return mirror
			})
		if got != "us.mirror.example" {
			t.Errorf("Fastest = %q, want the quickest mirror", got)
		}
		time.Sleep(time.Second) // give the losers time to finish
		synctest.Wait()
	})
}
