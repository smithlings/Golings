// Sound: the clerk hands the answer over, or sees that the customer has left

package latequote

import (
	"context"
	"fmt"
)

// Desk is where a till asks for prices.
type Desk struct {
	questions chan question
}

type question struct {
	product string
	answer  chan int
	left    <-chan struct{}
}

// Open returns a Desk with a clerk who asks lookup.
func Open(lookup func(product string) int) *Desk {
	d := &Desk{questions: make(chan question)}
	go d.clerk(lookup)
	return d
}

// Ask returns the price of a product in cents.
func (d *Desk) Ask(ctx context.Context, product string) (int, error) {
	q := question{left: ctx.Done(), product: product, answer: make(chan int)}
	select {
	case d.questions <- q:
	case <-ctx.Done():
		return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
	}
	select {
	case price := <-q.answer:
		return price, nil
	case <-ctx.Done():
		return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
	}
}

// Close sends the clerk home.
func (d *Desk) Close() { close(d.questions) }
