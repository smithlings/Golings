// Wrong: a goroutine takes the late answer, and the next question can be faster than it.

package latequote

import (
	"context"
	"fmt"
)

type Desk struct {
	questions chan string
	answers   chan int
}

func Open(lookup func(product string) int) *Desk {
	d := &Desk{questions: make(chan string), answers: make(chan int, 1)}
	go func() {
		for p := range d.questions {
			d.answers <- lookup(p)
		}
	}()
	return d
}

func (d *Desk) drain() {
	select {
	case <-d.answers:
	default:
	}
}

func (d *Desk) Ask(ctx context.Context, product string) (int, error) {
	select {
	case d.questions <- product:
	case <-ctx.Done():
		return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
	}
	select {
	case price := <-d.answers:
		return price, nil
	case <-ctx.Done():
		go func() { <-d.answers }()
		return 0, fmt.Errorf("price of %s: %w", product, ctx.Err())
	}
}

func (d *Desk) Close() { close(d.questions) }
