// I AM NOT DONE

// A retry loop is a promise about load and delay: at most N requests and
// at most so much waiting. Inside one layer the promise holds, and that
// layer's tests prove it. Put a caller that also retries on top, and every
// outer attempt runs the whole inner loop: requests multiply and waits add
// up, while each layer's tests still pass because each is tested alone.
// When a backend is down, that multiplied load arrives just when it can
// least take it. Retries belong in one layer, chosen on purpose: the one
// that knows whether a call is safe to repeat and how long to wait.
//
// Done when: with a Cart over a Client over the backend, as the shop wires
// them, a dead backend sees at most 3 requests per SKU and Total returns an
// error wrapping the backend's error, while a backend that fails twice and
// then answers still gets a price. Each part's own tests keep passing.
package stackedretries

import (
	"context"
	"fmt"
	"time"
)

// Client calls the pricing backend, retrying failed calls with doubling
// backoff.
type Client struct {
	Do       func(ctx context.Context, sku string) (int, error)
	Attempts int           // total tries; 0 means 3
	Backoff  time.Duration // wait before the second try; 0 means 100ms
}

// Price asks the backend for the price of sku in cents.
func (c *Client) Price(ctx context.Context, sku string) (int, error) {
	attempts, wait := c.Attempts, c.Backoff
	if attempts == 0 {
		attempts = 3
	}
	if wait == 0 {
		wait = 100 * time.Millisecond
	}
	var err error
	for i := range attempts {
		if i > 0 {
			select {
			case <-time.After(wait):
				wait *= 2
			case <-ctx.Done():
				return 0, fmt.Errorf("price %s: %w", sku, ctx.Err())
			}
		}
		var cents int
		if cents, err = c.Do(ctx, sku); err == nil {
			return cents, nil
		}
	}
	return 0, fmt.Errorf("price %s after %d tries: %w", sku, attempts, err)
}
