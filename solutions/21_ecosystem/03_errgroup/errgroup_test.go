package errgroup

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestFetchAllConcurrent(t *testing.T) {
	var running, peak atomic.Int32
	fetch := func(ctx context.Context, url string) (int, error) {
		n := running.Add(1)
		defer running.Add(-1)
		for {
			old := peak.Load()
			if n <= old || peak.CompareAndSwap(old, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		return len(url), nil
	}
	urls := []string{"a", "bb", "ccc", "dddd", "eeeee", "ffffff", "ggggggg", "hhhhhhhh", "iiiiiiiii"}
	got, err := FetchAll(t.Context(), urls, fetch)
	if err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}; !slices.Equal(got, want) {
		t.Errorf("FetchAll = %v, want %v (keep each result at its url's index)", got, want)
	}
	if p := peak.Load(); p != 3 {
		t.Errorf("at most %d fetches ran at once, want exactly 3 (SetLimit(3))", p)
	}
}

func TestFetchAllCancelsOnError(t *testing.T) {
	errDown := errors.New("503 from mirror-2")
	fetch := func(ctx context.Context, url string) (int, error) {
		if url == "mirror-2" {
			time.Sleep(10 * time.Millisecond)
			return 0, errDown
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(3 * time.Second):
			return 1, nil
		}
	}
	start := time.Now()
	_, err := FetchAll(t.Context(), []string{"mirror-1", "mirror-2", "mirror-3"}, fetch)
	if !errors.Is(err, errDown) {
		t.Errorf("FetchAll error = %v, want the first error, %v", err, errDown)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("FetchAll took %v. The other fetches should be cancelled as soon as one fails", took)
	}
}
