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
	"slices"
	"sync"
	"time"
)

// ErrClosed means that the shop is closed and did not accept the order.
var ErrClosed = errors.New("we are closed")

// Kitchen is a shop with one cook.
type Kitchen struct {
	places  chan struct{} // has one entry for each order that waits
	closing chan struct{} // is closed when the shop closes
	stop    context.CancelFunc
	over    chan struct{} // is closed when the cook has gone home
	left    []string      // may be read when over is closed

	mu     sync.Mutex // Accept says yes, or Close says no: never both at once
	closed bool
	orders chan string // has room for everybody who has a place
}

// Open opens the shop. Up to waiting orders can wait while cook works on another.
func Open(waiting int, cook func(ctx context.Context, order string) error) *Kitchen {
	ctx, stop := context.WithCancel(context.Background())
	k := &Kitchen{
		places:  make(chan struct{}, waiting),
		closing: make(chan struct{}),
		stop:    stop,
		over:    make(chan struct{}),
		orders:  make(chan string, waiting),
	}
	go k.work(ctx, cook)
	return k
}

func (k *Kitchen) work(ctx context.Context, cook func(ctx context.Context, order string) error) {
	defer close(k.over)
	for order := range k.orders {
		<-k.places
		if ctx.Err() != nil || cook(ctx, order) != nil {
			k.left = append(k.left, order)
		}
	}
}

// Accept accepts an order, or says why not. It may have to wait for a free place.
func (k *Kitchen) Accept(ctx context.Context, order string) error {
	// All the waiting happens here, without the lock and before any promise.
	select {
	case k.places <- struct{}{}:
	case <-k.closing:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return ErrClosed
	}
	k.orders <- order // does not wait: this order has a place
	return nil
}

// Close closes the shop and returns the orders that were accepted and not finished.
func (k *Kitchen) Close(limit time.Duration) []string {
	k.mu.Lock()
	if !k.closed {
		k.closed = true
		close(k.closing)
		close(k.orders) // nobody is sending: that needs the lock, and looks at closed
		timer := time.AfterFunc(limit, k.stop)
		defer timer.Stop()
		defer k.stop()
	}
	k.mu.Unlock()
	<-k.over
	return slices.Clone(k.left)
}
