package durations

import (
	"testing"
	"time"
)

func TestParseTimeout(t *testing.T) {
	cases := map[string]time.Duration{
		"1m30s": 90 * time.Second,
		"250ms": 250 * time.Millisecond,
		"2h":    2 * time.Hour,
	}
	for in, want := range cases {
		got, err := ParseTimeout(in)
		if err != nil || got != want {
			t.Errorf("ParseTimeout(%q) = %v, %v; want %v (time.ParseDuration)", in, got, err, want)
		}
	}
	if _, err := ParseTimeout("30"); err == nil {
		t.Errorf(`ParseTimeout("30") returned no error: time.Duration(30) is 30 nanoseconds, not seconds. Require a unit`)
	}
}

func TestBackoff(t *testing.T) {
	if got := Backoff(3); got != 600*time.Millisecond {
		t.Errorf("Backoff(3) = %v, want 600ms: time.Duration(600) is 600 nanoseconds; multiply by time.Millisecond", got)
	}
}

func TestExpired(t *testing.T) {
	issued := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	if Expired(issued, issued.Add(59*time.Minute), time.Hour) {
		t.Errorf("a token 59 minutes old with a 1h ttl should not be expired")
	}
	if !Expired(issued, issued.Add(61*time.Minute), time.Hour) {
		t.Errorf("a token 61 minutes old with a 1h ttl should be expired: Unix() counts seconds but int64(ttl) counts nanoseconds (use now.Sub(issued))")
	}
}
