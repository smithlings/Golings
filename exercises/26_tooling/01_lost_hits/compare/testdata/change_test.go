package losthits

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"sync"
	"testing"
)

func TestCountsStick(t *testing.T) {
	var h Hits
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { h.Hit("/orders") })
	}
	wg.Wait()
	h.Hit("/health")
	if got := h.Count("/orders"); got != 50 {
		t.Errorf("Count(/orders) = %d after 50 hits, want 50", got)
	}
	if got := h.Count("/health"); got != 1 {
		t.Errorf("Count(/health) = %d after 1 hit, want 1", got)
	}
}

func TestSnapshotCopy(t *testing.T) {
	var h Hits
	if got := h.Snapshot(); len(got) != 0 {
		t.Errorf("Snapshot of a new Hits = %v, want it empty", got)
	}
	h.Hit("/a")
	h.Hit("/a")
	h.Hit("/b")
	snap := h.Snapshot()
	if snap["/a"] != 2 || snap["/b"] != 1 || len(snap) != 2 {
		t.Fatalf("Snapshot = %v, want map[/a:2 /b:1]", snap)
	}
	snap["/a"] = 100
	h.Hit("/b")
	if got := h.Count("/a"); got != 2 {
		t.Errorf("changing a snapshot changed the counter: Count(/a) = %d, want 2", got)
	}
	if snap["/b"] != 1 {
		t.Errorf("a snapshot moved after it was taken: /b = %d, want 1", snap["/b"])
	}
}

// Every request hits /login and then /home, so at any one moment there
// cannot be more /home hits than /login hits. A snapshot that mixes two
// moments can show it.
func TestSnapshotIsOneMoment(t *testing.T) {
	var h Hits
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 2000 {
				h.Hit("/login")
				h.Hit("/home")
			}
		})
	}
	for range 4000 {
		snap := h.Snapshot()
		if snap["/home"] > snap["/login"] {
			t.Errorf("snapshot has %d /home but only %d /login: it mixes two moments", snap["/home"], snap["/login"])
			break
		}
	}
	wg.Wait()
	snap := h.Snapshot()
	if snap["/login"] != 8000 || snap["/home"] != 8000 {
		t.Errorf("final Snapshot = %v, want 8000 of each", snap)
	}
}
