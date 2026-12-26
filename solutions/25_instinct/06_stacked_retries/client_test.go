package stackedretries

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var errDown = errors.New("backend down")

// backend fails the first failures calls and then answers 250 cents.
type backend struct {
	failures, calls int
}

func (b *backend) Do(ctx context.Context, sku string) (int, error) {
	b.calls++
	if b.calls <= b.failures {
		return 0, errDown
	}
	return 250, nil
}

func TestClientRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &backend{failures: 2}
		c := &Client{Do: b.Do}
		start := time.Now()
		cents, err := c.Price(t.Context(), "tea-001")
		if err != nil || cents != 250 {
			t.Fatalf("Price = %d, %v, want 250 after two failures", cents, err)
		}
		if b.calls != 3 || time.Since(start) != 300*time.Millisecond {
			t.Errorf("%d calls in %v, want 3 calls in 300ms", b.calls, time.Since(start))
		}
	})
}

func TestClientGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &backend{failures: 100}
		c := &Client{Do: b.Do}
		if _, err := c.Price(t.Context(), "tea-001"); !errors.Is(err, errDown) {
			t.Fatalf("Price error = %v, want it to wrap errDown", err)
		}
		if b.calls != 3 {
			t.Errorf("dead backend got %d calls, want 3", b.calls)
		}
	})
}
