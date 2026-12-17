package losthits

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"fmt"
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

// Every request hits /login/N and then /home/N, so at any one moment there
// cannot be more /home/N hits than /login/N hits. A snapshot that mixes two
// moments can show it. There are many pairs of paths, so that some pair has
// its two counters in different places however the counters are stored.
func TestSnapshotIsOneMoment(t *testing.T) {
	const pairs, writers, rounds = 32, 4, 300
	var h Hits
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for r := range rounds * pairs {
				p := (r + w*7) % pairs
				h.Hit(fmt.Sprintf("/login/%d", p))
				h.Hit(fmt.Sprintf("/home/%d", p))
			}
		})
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	bad := ""
	for bad == "" {
		snap := h.Snapshot()
		for p := range pairs {
			login, home := snap[fmt.Sprintf("/login/%d", p)], snap[fmt.Sprintf("/home/%d", p)]
			if home > login {
				bad = fmt.Sprintf("snapshot has %d /home/%d but only %d /login/%d: it mixes two moments", home, p, login, p)
				break
			}
		}
		select {
		case <-done:
			if bad == "" {
				bad = "-"
			}
		default:
		}
	}
	<-done
	if bad != "-" {
		t.Error(bad)
	}
	snap := h.Snapshot()
	for p := range pairs {
		want := writers * rounds
		if snap[fmt.Sprintf("/login/%d", p)] != want || snap[fmt.Sprintf("/home/%d", p)] != want {
			t.Fatalf("final Snapshot for pair %d = %d /login, %d /home, want %d of each", p, snap[fmt.Sprintf("/login/%d", p)], snap[fmt.Sprintf("/home/%d", p)], want)
		}
	}
}
