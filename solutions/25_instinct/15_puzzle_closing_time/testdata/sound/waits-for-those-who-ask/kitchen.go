// Sound: counts the customers who are in Accept. Close sends away those who wait, lets the count go down to zero, and closes the channel after that.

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
	orders  chan string
	stop    context.CancelFunc
	over    chan struct{} // is closed when the cook has gone home
	left    []string      // may be read when over is closed
	once    sync.Once
	closing chan struct{}

	mu     sync.Mutex
	closed bool
	asking sync.WaitGroup // customers who are in Accept
}

// Open opens the shop. Up to waiting orders can wait while cook works on another.
func Open(waiting int, cook func(ctx context.Context, order string) error) *Kitchen {
	ctx, stop := context.WithCancel(context.Background())
	k := &Kitchen{orders: make(chan string, waiting), stop: stop, closing: make(chan struct{}), over: make(chan struct{})}
	go func() {
		defer close(k.over)
		for order := range k.orders {
			if ctx.Err() != nil || cook(ctx, order) != nil {
				k.left = append(k.left, order)
			}
		}
	}()
	return k
}

// Accept accepts an order, or says why not. It may have to wait for a free place.
func (k *Kitchen) Accept(ctx context.Context, order string) error {
	k.mu.Lock()
	if k.closed {
		k.mu.Unlock()
		return ErrClosed
	}
	k.asking.Add(1)
	k.mu.Unlock()
	defer k.asking.Done()
	select {
	case k.orders <- order:
		return nil
	case <-k.closing:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close closes the shop and returns the orders that were accepted and not finished.
func (k *Kitchen) Close(limit time.Duration) []string {
	k.once.Do(func() {
		k.mu.Lock()
		k.closed = true
		k.mu.Unlock()
		time.AfterFunc(limit, k.stop)
		close(k.closing) // whoever waits for a place goes home
		k.asking.Wait()
		close(k.orders) // nobody is left who could send
	})
	<-k.over
	return slices.Clone(k.left)
}
