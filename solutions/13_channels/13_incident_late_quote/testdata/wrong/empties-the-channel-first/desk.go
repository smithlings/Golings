// Wrong: when the next question comes at once, the late answer is not there yet.

package latequote

import (
	"context"
	"fmt"
)

// Desk is where a till asks for prices.
type Desk struct {
	questions chan string
	answers   chan int
}

// Open returns a Desk with a clerk who asks lookup.
func Open(lookup func(product string) int) *Desk {
	d := &Desk{
		questions: make(chan string),
		answers:   make(chan int, 1), // the clerk does not wait for a customer who has left
	}
	go d.clerk(lookup)
	return d
}

// Ask returns the price of a product in cents.
func (d *Desk) Ask(ctx context.Context, product string) (int, error) {
	select {
	case <-d.answers:
	default:
	}
	select {
	case d.questions <- product:
	case <-ctx.Done():
		return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
	}
	select {
	case price := <-d.answers:
		return price, nil
	case <-ctx.Done():
		return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
	}
}

// Close sends the clerk home.
func (d *Desk) Close() { close(d.questions) }
