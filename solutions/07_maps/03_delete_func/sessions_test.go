package sessions

import (
	"testing"
	"time"
)

func TestEvict(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	lastSeen := map[string]time.Time{
		"a1": now.Add(-5 * time.Minute),
		"b2": now.Add(-45 * time.Minute),
		"c3": now.Add(-2 * time.Hour),
		"d4": now,
	}
	removed := Evict(lastSeen, now, 30*time.Minute)
	if removed != 2 {
		t.Errorf("Evict removed %d sessions, want 2", removed)
	}
	if len(lastSeen) != 2 {
		t.Errorf("%d sessions left, want 2", len(lastSeen))
	}
	for _, id := range []string{"b2", "c3"} {
		if _, ok := lastSeen[id]; ok {
			t.Errorf("expired session %s is still there", id)
		}
	}
}
