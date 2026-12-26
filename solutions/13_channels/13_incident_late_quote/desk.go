// Ticket 2291, from the manager of a shop for restaurants, on Friday:
//
//	Till 3 shows wrong prices again. It was right until a quarter to eleven, and then it
//	was wrong for everybody, until I switched it off and on. We had the same three weeks
//	ago. Both times it was the day of the new price list.
//
// Every till has a Desk of its own, and scans one product after the other. The colleague on call
// has put what is known into till3.log. Read the log and the code, and fill in PREDICT.md
// first.
//
// Done when:
//
//   - Open(lookup) returns a Desk. Its clerk asks lookup, one question at a time. A lookup
//     can take long, and nobody can interrupt it.
//   - Ask(ctx, product) returns the price that lookup gave for this question, not for an earlier
//     one about another product or about the same.
//   - When ctx ends first, Ask returns its error at once. The clerk goes on with the next
//     question as soon as lookup is done, however many customers have left.
//   - Close ends the clerk. Nobody calls Ask after it.
//   - Scan, on a Till with a Desk, returns the line for the screen, such as "milk 1.19". After 2
//     seconds without a price it is "milk ?", and the cashier scans the product again.
package latequote

import (
	"context"
	"fmt"
)

// Desk is where a till asks for prices.
type Desk struct {
	questions chan question
}

// question has a channel of its own for the answer. A late answer ends there, and nobody
// reads it.
type question struct {
	product string
	answer  chan int
}

// Open returns a Desk with a clerk who asks lookup.
func Open(lookup func(product string) int) *Desk {
	d := &Desk{questions: make(chan question)}
	go d.clerk(lookup)
	return d
}

// Ask returns the price of a product in cents.
func (d *Desk) Ask(ctx context.Context, product string) (int, error) {
	// Room for one, so that the clerk never waits.
	q := question{product: product, answer: make(chan int, 1)}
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
