// Sound: one goroutine owns the list of orders. Yes and no both come from it, so they cannot cross, and there is no lock.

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

// Kitchen is a shop with one cook. The goroutine in run owns the list of waiting orders and
// decides everything, so there is no lock.
type Kitchen struct {
	accept  chan string
	closing chan struct{} // is closed when the shop closes
	once    sync.Once
	stop    context.CancelFunc
	over    chan struct{} // is closed when run has ended
	left    []string      // may be read when over is closed
}

// Open opens the shop. Up to waiting orders can wait while cook works on another.
func Open(waiting int, cook func(ctx context.Context, order string) error) *Kitchen {
	ctx, stop := context.WithCancel(context.Background())
	k := &Kitchen{accept: make(chan string), closing: make(chan struct{}), stop: stop, over: make(chan struct{})}
	go k.run(ctx, waiting, cook)
	return k
}

func (k *Kitchen) run(ctx context.Context, waiting int, cook func(ctx context.Context, order string) error) {
	defer close(k.over)
	var queue []string
	cooked := make(chan error, 1)
	busy, closing := "", k.closing // busy is the order on the stove
	cooking := false
	for {
		if !cooking && len(queue) > 0 && ctx.Err() == nil {
			busy, queue, cooking = queue[0], queue[1:], true
			go func() { cooked <- cook(ctx, busy) }()
		}
		if closing == nil && !cooking {
			k.left = append(k.left, queue...)
			return
		}
		// A nil channel is never ready. So nobody gets a place while all are taken, and
		// nobody at all when the shop closes.
		accept := k.accept
		if closing == nil || len(queue) == waiting {
			accept = nil
		}
		select {
		case order := <-accept:
			queue = append(queue, order)
		case err := <-cooked:
			cooking = false
			if err != nil {
				k.left = append(k.left, busy)
			}
		case <-closing:
			closing = nil
		}
	}
}

// Accept accepts an order, or says why not. It may have to wait for a free place.
func (k *Kitchen) Accept(ctx context.Context, order string) error {
	select {
	case k.accept <- order: // run has it now, and that is the promise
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
	return slices.Clone(k.left)
}
