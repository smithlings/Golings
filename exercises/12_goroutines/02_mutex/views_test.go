package mutex

import (
	"sync"
	"testing"
)

func TestConcurrentHits(t *testing.T) {
	views := NewViews()
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() { views.Hit("/pricing") })
		wg.Go(func() { views.Hit("/docs") })
		wg.Go(func() { _ = views.Count("/docs") })
	}
	wg.Wait()
	if got := views.Count("/pricing"); got != 200 {
		t.Errorf("Count(/pricing) = %d, want 200: concurrent increments were lost", got)
	}
	if got := views.Count("/docs"); got != 200 {
		t.Errorf("Count(/docs) = %d, want 200", got)
	}
}
