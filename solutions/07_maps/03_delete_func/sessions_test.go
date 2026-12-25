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
		"e5": now.Add(-30 * time.Minute), // exactly ttl ago, which is not more than ttl
	}
	removed := Evict(lastSeen, now, 30*time.Minute)
	if removed != 2 {
		t.Errorf("Evict removed %d sessions, want 2", removed)
	}
	for _, id := range []string{"a1", "d4", "e5"} {
		if _, ok := lastSeen[id]; !ok {
			t.Errorf("session %s, last seen %v ago or less, is gone", id, 30*time.Minute)
		}
	}
	for _, id := range []string{"b2", "c3"} {
		if _, ok := lastSeen[id]; ok {
			t.Errorf("expired session %s is still there", id)
		}
	}
}
