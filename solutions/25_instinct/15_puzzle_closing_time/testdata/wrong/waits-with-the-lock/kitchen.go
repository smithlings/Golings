// Wrong: Accept keeps the lock while it waits for a place. Close waits for that lock, and the limit has not even begun.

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
	orders chan string
	stop   context.CancelFunc
	over   chan struct{} // is closed when the cook has gone home
	left   []string      // may be read when over is closed
	once   sync.Once
	mu     sync.RWMutex
	closed bool
}

// Open opens the shop. Up to waiting orders can wait while cook works on another.
func Open(waiting int, cook func(ctx context.Context, order string) error) *Kitchen {
	ctx, stop := context.WithCancel(context.Background())
	k := &Kitchen{orders: make(chan string, waiting), stop: stop, over: make(chan struct{})}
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
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.closed {
		return ErrClosed
	}
	select {
	case k.orders <- order:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close closes the shop and returns the orders that were accepted and not finished.
func (k *Kitchen) Close(limit time.Duration) []string {
	k.mu.Lock()
	if !k.closed {
		k.closed = true
		close(k.orders)
		time.AfterFunc(limit, k.stop)
	}
	k.mu.Unlock()
	<-k.over
	return slices.Clone(k.left)
}
