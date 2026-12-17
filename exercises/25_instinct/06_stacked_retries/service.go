package stackedretries

import (
	"context"
	"fmt"
	"time"
)

// Pricer is anything that can price a SKU. *Client is one.
type Pricer interface {
	Price(ctx context.Context, sku string) (int, error)
}

// Cart totals a basket. Pricing is flaky, so it tries each SKU up to 3
// times, a second apart.
type Cart struct {
	Prices Pricer
}

// Total returns the sum of the prices of skus in cents.
func (c *Cart) Total(ctx context.Context, skus []string) (int, error) {
	total := 0
	for _, sku := range skus {
		var cents int
		var err error
		for try := range 3 {
			if try > 0 {
				select {
				case <-time.After(time.Second):
				case <-ctx.Done():
					return 0, fmt.Errorf("total: %w", ctx.Err())
				}
			}
			if cents, err = c.Prices.Price(ctx, sku); err == nil {
				break
			}
		}
		if err != nil {
			return 0, fmt.Errorf("total: %w", err)
		}
		total += cents
	}
	return total, nil
}
