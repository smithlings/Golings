// I AM NOT DONE

// This is a puzzle. Fill in PREDICT.md first. The runner does not start the tests before
// that.
//
// A pizzeria takes orders over the internet. One cook makes them, one after the other. A few
// orders can wait, and when all those places are taken, the next customer waits until one is
// free. "Accepted" on the screen of a customer is a promise.
//
// At ten the shop closes. So far it turns off the light: whoever was still waiting
// got neither a pizza nor a word.
//
// Done when: on a Kitchen from Open, with room for at least one waiting order,
//   - Accept returns nil when the order is accepted. The orders are cooked in the order in
//     which they were accepted.
//   - while a customer waits for a place, Accept returns the error of ctx as soon as ctx
//     ends, and ErrClosed as soon as the shop closes.
//   - Close refuses new orders from now on, and has the accepted ones finished. It returns
//     when that is done.
//   - Close waits no longer than limit. Then it ends the ctx of the cook, starts no more
//     orders, and returns those that are not finished, in their order.
//   - so an order that was accepted is either finished or in the list from Close, and one
//     that was refused is neither. That also holds if Accept and Close happen at the same
//     moment.
//   - Close can be called more than once, also at the same time. The first call decides the
//     limit. All calls return when it is over, with the same list.
//   - after that the Kitchen has no goroutine left.
//
// The cook returns nil when the order is finished, sometimes just after his ctx has ended.
// He returns an error only when it has ended before he was finished, and he does so soon.
package closingtime

import (
	"context"
	"errors"
	"time"
)

// ErrClosed means that the shop is closed and did not accept the order.
var ErrClosed = errors.New("we are closed")

// Kitchen is a shop with one cook.
type Kitchen struct {
	orders chan string
	stop   context.CancelFunc
	over   chan struct{} // is closed when the cook has gone home
}

// Open opens the shop. Up to waiting orders can wait while cook works on another.
func Open(waiting int, cook func(ctx context.Context, order string) error) *Kitchen {
	ctx, stop := context.WithCancel(context.Background())
	k := &Kitchen{orders: make(chan string, waiting), stop: stop, over: make(chan struct{})}
	go func() {
		defer close(k.over)
		for {
			select {
			case <-ctx.Done():
				return
			case order := <-k.orders:
				cook(ctx, order)
			}
		}
	}()
	return k
}

// Accept accepts an order, or says why not. It may have to wait for a free place.
func (k *Kitchen) Accept(ctx context.Context, order string) error {
	select {
	case k.orders <- order:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close closes the shop and returns the orders that were accepted and not finished.
func (k *Kitchen) Close(limit time.Duration) []string {
	k.stop()
	<-k.over
	return nil
}
