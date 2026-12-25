//go:build stage3

// Stage 3 of 4. A service that was down is back, and all its clients that failed together
// now come back together. Do spreads them out:
//   - after a Retry-After, it adds a random extra time, spread over a whole second,
//   - without one, or with one that it cannot read, it waits a random time of at most
//     200ms, then 400ms, then 800ms. At least half of each is random.
//
// A Retry-After of 0 and one with a date in the past may count as either.

package retryclient

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetryAfterIsSpreadOut(t *testing.T) {
	for _, tt := range []struct {
		form  string
		value func() string
	}{
		{"7", func() string { return "7" }},
		{"a date 7s ahead", func() string { return time.Now().Add(7 * time.Second).UTC().Format(http.TimeFormat) }},
	} {
		shortest, longest := firstWaits(t, tt.value)
		if shortest < 7*time.Second || longest > 8*time.Second {
			t.Errorf("after Retry-After: %s, 100 clients waited %v to %v, want 7s to 8s", tt.form, shortest, longest)
		}
		if longest-shortest < 500*time.Millisecond {
			t.Errorf("after Retry-After: %s, 100 clients all came back within %v, want a random extra time spread over 1s", tt.form, longest-shortest)
		}
	}
}

func TestWaitsDifferWithoutARetryAfterOfUse(t *testing.T) {
	for _, tt := range []struct {
		value string
		limit time.Duration
	}{
		{"soon", 200 * time.Millisecond},
		{"7 seconds", 200 * time.Millisecond},
		{"1.5", 200 * time.Millisecond},
		{"0", time.Second},
		{"Fri, 31 Dec 1999 23:59:59 GMT", time.Second}, // synctest's clock starts in 2000
	} {
		shortest, longest := firstWaits(t, func() string { return tt.value })
		if longest > tt.limit {
			t.Errorf("after Retry-After: %s, a client waited %v, want at most %v", tt.value, longest, tt.limit)
		}
		if longest-shortest < 50*time.Millisecond {
			t.Errorf("after Retry-After: %s, 100 clients all came back within %v, want a random wait", tt.value, longest-shortest)
		}
	}
}

// firstWaits sends 100 clients the same Retry-After and returns the shortest
// and the longest wait after it.
func firstWaits(t *testing.T, retryAfter func() string) (shortest, longest time.Duration) {
	t.Helper()
	var waits []time.Duration
	for range 100 {
		synctest.Test(t, func(t *testing.T) {
			s := &service{t: t, answers: []answer{{status: 503, retryAfter: retryAfter()}, {status: 200}}}
			s.do(newRequest(t, "GET", ""))
			s.want("", nil, 2)
			waits = append(waits, s.waits()...)
		})
		if t.Failed() {
			t.FailNow()
		}
	}
	return slices.Min(waits), slices.Max(waits)
}

// Without Retry-After the waits are random, so this looks at 100 clients.
func TestWaitsGrowAndDiffer(t *testing.T) {
	all := make([][]time.Duration, Attempts-1)
	for range 100 {
		synctest.Test(t, func(t *testing.T) {
			busy := answer{status: 503}
			s := &service{t: t, answers: []answer{busy, busy, busy, busy}}
			s.do(newRequest(t, "GET", ""))
			s.want("", &StatusError{Code: 503}, Attempts)
			for i, w := range s.waits() {
				if i < len(all) {
					all[i] = append(all[i], w)
				}
			}
		})
		if t.Failed() {
			return
		}
	}
	for i, waits := range all {
		limit := 200 * time.Millisecond << i
		shortest, longest := slices.Min(waits), slices.Max(waits)
		if longest > limit {
			t.Errorf("wait %d took up to %v, want at most %v", i+1, longest, limit)
		}
		if longest <= limit/2 {
			t.Errorf("wait %d took at most %v in 100 clients, want up to %v", i+1, longest, limit)
		}
		if longest-shortest < limit/4 {
			t.Errorf("wait %d took %v to %v in 100 clients, so they come back almost together; want at least half of %v to be random", i+1, shortest, longest, limit)
		}
	}
}
