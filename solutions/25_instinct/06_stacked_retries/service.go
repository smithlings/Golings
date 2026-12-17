package stackedretries

import (
	"context"
	"fmt"
)

// Pricer is anything that can price a SKU. *Client is one, and it already
// retries, so Cart does not.
type Pricer interface {
	Price(ctx context.Context, sku string) (int, error)
}

// Cart totals a basket.
type Cart struct {
	Prices Pricer
}

// Total returns the sum of the prices of skus in cents.
func (c *Cart) Total(ctx context.Context, skus []string) (int, error) {
	total := 0
	for _, sku := range skus {
		cents, err := c.Prices.Price(ctx, sku)
		if err != nil {
			return 0, fmt.Errorf("total: %w", err)
		}
		total += cents
	}
	return total, nil
}
