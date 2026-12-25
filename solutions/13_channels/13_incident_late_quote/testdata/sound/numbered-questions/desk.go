// Sound: every question has a number, and Ask drops an answer with another one.

package latequote

import (
	"context"
	"fmt"
)

// Desk is where a till asks for prices.
type Desk struct {
	questions chan numbered
	last      int
	answers   chan answer
}

type numbered struct {
	n       int
	product string
}

type answer struct {
	n     int
	price int
}

// Open returns a Desk with a clerk who asks lookup.
func Open(lookup func(product string) int) *Desk {
	d := &Desk{
		questions: make(chan numbered),
		answers:   make(chan answer, 1), // the clerk does not wait for a customer who has left
	}
	go d.clerk(lookup)
	return d
}

// Ask returns the price of a product in cents.
func (d *Desk) Ask(ctx context.Context, product string) (int, error) {
	d.last++
	n := d.last
	for asked := false; !asked; {
		select {
		case d.questions <- numbered{n, product}:
			asked = true
		case <-d.answers: // late, and the clerk may be waiting to give the next one
		case <-ctx.Done():
			return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
		}
	}
	for {
		select {
		case a := <-d.answers:
			if a.n == n {
				return a.price, nil
			}
		case <-ctx.Done():
			return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
		}
	}
}

// Close sends the clerk home.
func (d *Desk) Close() { close(d.questions) }
