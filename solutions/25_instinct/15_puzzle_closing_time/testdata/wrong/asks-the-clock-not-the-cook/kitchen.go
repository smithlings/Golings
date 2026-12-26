// Wrong: looks whether the time is up, and not at what the cook said. A pizza that was finished at the last moment is reported as missing.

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
		if ctx.Err() == nil {
			cook(ctx, order)
		}
		if ctx.Err() != nil {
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
