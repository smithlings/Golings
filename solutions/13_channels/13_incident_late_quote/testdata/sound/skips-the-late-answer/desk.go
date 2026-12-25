// Sound: the desk counts the answers that are still on their way, and skips them.

package latequote

import (
	"context"
	"fmt"
)

type Desk struct {
	questions chan string
	answers   chan int
	late      int // answers on their way that nobody waits for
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

func (d *Desk) Ask(ctx context.Context, product string) (int, error) {
	fail := func() (int, error) { return 0, fmt.Errorf("price of %s: %w", product, ctx.Err()) }
	for ; d.late > 0; d.late-- {
		select {
		case <-d.answers:
		case <-ctx.Done():
			return fail()
		}
	}
	select {
	case d.questions <- product:
	case <-ctx.Done():
		return fail()
	}
	select {
	case price := <-d.answers:
		return price, nil
	case <-ctx.Done():
		d.late++
		return fail()
	}
}

func (d *Desk) Close() { close(d.questions) }
