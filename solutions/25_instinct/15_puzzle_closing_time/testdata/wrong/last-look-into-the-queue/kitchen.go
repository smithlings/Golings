// Wrong: the cook looks into the queue one last time and goes home. An order that slips in after that look was accepted, and nobody will ever see it.

package closingtime

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrClosed means that the shop is closed and did not accept the order.
var ErrClosed = errors.New("we are closed")

// Kitchen is a shop with one cook.
type Kitchen struct {
	orders  chan string
	closing chan struct{} // is closed when the shop closes
	stop    context.CancelFunc
	over    chan struct{} // is closed when the cook has gone home
	left    []string
	once    sync.Once
}

// Open opens the shop. Up to waiting orders can wait while cook works on another.
func Open(waiting int, cook func(ctx context.Context, order string) error) *Kitchen {
	ctx, stop := context.WithCancel(context.Background())
	k := &Kitchen{orders: make(chan string, waiting), closing: make(chan struct{}), stop: stop, over: make(chan struct{})}
	do := func(order string) {
		if ctx.Err() != nil || cook(ctx, order) != nil {
			k.left = append(k.left, order)
		}
	}
	go func() {
		defer close(k.over)
		for {
			select {
			case order := <-k.orders:
				do(order)
			case <-k.closing:
				for {
					select {
					case order := <-k.orders:
						do(order)
					default:
						return
					}
				}
			}
		}
	}()
	return k
}

// Accept accepts an order, or says why not. It may have to wait for a free place.
func (k *Kitchen) Accept(ctx context.Context, order string) error {
	select {
	case <-k.closing:
		return ErrClosed
	default:
	}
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
		close(k.closing)
		time.AfterFunc(limit, k.stop)
	})
	<-k.over
	return k.left
}
