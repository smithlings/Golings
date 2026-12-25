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
			t.Errorf("ParseTimeout(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := ParseTimeout("30"); err == nil {
		t.Errorf(`ParseTimeout("30") returned no error. Without a unit there is no way to know what 30 means`)
	}
}

func TestBackoff(t *testing.T) {
	for attempt, want := range map[int]time.Duration{
		1: 200 * time.Millisecond, 3: 600 * time.Millisecond, 5: time.Second,
	} {
		if got := Backoff(attempt); got != want {
			t.Errorf("Backoff(%d) = %v, want %v", attempt, got, want)
		}
	}
}

func TestExpired(t *testing.T) {
	issued := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	if Expired(issued, issued.Add(59*time.Minute), time.Hour) {
		t.Errorf("a token 59 minutes old with a 1h ttl should not be expired")
	}
	if !Expired(issued, issued.Add(61*time.Minute), time.Hour) {
		t.Errorf("a token 61 minutes old with a 1h ttl should be expired")
	}
	if Expired(issued, issued.Add(time.Hour), time.Hour) {
		t.Errorf("a token exactly 1h old with a 1h ttl should not be expired yet")
	}
	if !Expired(issued, issued.Add(time.Hour+500*time.Millisecond), time.Hour) {
		t.Errorf("a token 1h and 500ms old with a 1h ttl should be expired")
	}
}
