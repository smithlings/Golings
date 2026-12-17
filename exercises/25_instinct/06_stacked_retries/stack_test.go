package stackedretries

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// TestShopStack wires the parts the way the shop does: Cart over Client
// over the backend.
func TestShopStack(t *testing.T) {
	t.Run("dead backend", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			b := &backend{failures: 1000}
			cart := &Cart{Prices: &Client{Do: b.Do}}
			start := time.Now()
			_, err := cart.Total(t.Context(), []string{"tea-001"})
			if !errors.Is(err, errDown) {
				t.Errorf("Total error = %v, want it to wrap errDown", err)
			}
			if b.calls > 3 {
				t.Errorf("one SKU on a dead backend made %d requests and the user waited %v, want at most 3 requests: the client retries and the service retries each of its attempts, so the retries multiply and the user waits through both sets of backoff. Pick one layer to own the retries and let the other pass the error up with %%w", b.calls, time.Since(start))
			}
		})
	})
	t.Run("flaky backend", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			b := &backend{failures: 2}
			cart := &Cart{Prices: &Client{Do: b.Do}}
			if got, err := cart.Total(t.Context(), []string{"tea-001"}); err != nil || got != 250 {
				t.Errorf("Total = %d, %v, want 250: a backend that fails twice and then answers must still work", got, err)
			}
		})
	})
}
