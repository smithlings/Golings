// Wrong: Close first waits until no customer is in Accept, and only then says that the shop closes. Those who wait for a place hear nothing, and the limit has not begun.

package closingtime

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrClosed means that the shop is closed and did not accept the order.
var ErrClosed = errors.New("we are closed")

type Kitchen struct {
	mu      sync.RWMutex // held for reading during an Accept
	once    sync.Once
	closing chan struct{}
	orders  chan string
	stop    context.CancelFunc
	over    chan struct{}
	left    []string
}

func Open(waiting int, cook func(ctx context.Context, order string) error) *Kitchen {
	ctx, stop := context.WithCancel(context.Background())
	k := &Kitchen{orders: make(chan string, waiting), closing: make(chan struct{}), stop: stop, over: make(chan struct{})}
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

func (k *Kitchen) Accept(ctx context.Context, order string) error {
	k.mu.RLock()
	defer k.mu.RUnlock()
	select {
	case <-k.closing:
		return ErrClosed
	default:
	}
	select {
	case k.orders <- order:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-k.closing:
		return ErrClosed
	}
}

func (k *Kitchen) Close(limit time.Duration) []string {
	k.once.Do(func() {
		defer time.AfterFunc(limit, k.stop).Stop()
		k.mu.Lock()
		close(k.closing)
		close(k.orders)
		k.mu.Unlock()
		<-k.over
		k.stop()
	})
	return k.left
}
