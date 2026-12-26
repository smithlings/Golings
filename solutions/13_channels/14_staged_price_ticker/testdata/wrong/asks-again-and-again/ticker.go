// Wrong: stage 2: while nothing waits, the goroutine of the display asks for the next price without a pause

package ticker

import "sync"

type Price struct {
	Product string
	Cents   int
}

type board struct {
	mu     sync.Mutex
	wake   *sync.Cond
	newest map[string]Price
	queue  []string
	closed bool
}

func Run(in <-chan Price, shows ...func(Price)) {
	var wg sync.WaitGroup
	var boards []*board
	for _, show := range shows {
		b := &board{newest: map[string]Price{}}
		b.wake = sync.NewCond(&b.mu)
		boards = append(boards, b)
		wg.Go(func() { b.serve(show) })
	}
	for p := range in {
		for _, b := range boards {
			b.mu.Lock()
			if _, ok := b.newest[p.Product]; !ok {
				b.queue = append(b.queue, p.Product)
			}
			b.newest[p.Product] = p
			b.mu.Unlock()
			b.wake.Signal()
		}
	}
	for _, b := range boards {
		b.mu.Lock()
		b.closed = true
		b.mu.Unlock()
		b.wake.Signal()
	}
	wg.Wait()
}

func (b *board) serve(show func(Price)) {
	for {
		b.mu.Lock()
		if len(b.queue) == 0 && !b.closed {
			b.mu.Unlock()
			continue
		}
		if len(b.queue) == 0 {
			b.mu.Unlock()
			return
		}
		name := b.queue[0]
		b.queue = b.queue[1:]
		p := b.newest[name]
		delete(b.newest, name)
		b.mu.Unlock()
		show(p)
	}
}
