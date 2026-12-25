// Sound: a mutex guards the newest prices, and a channel with room for one wakes the display.

package ticker

import "sync"

// Price is what the shop pays for one gram. Product is never empty. Cents is 0 for what the shop
// does not buy today.
type Price struct {
	Product string
	Cents   int
}

// window is what one display still has to show.
type window struct {
	mu     sync.Mutex
	newest map[string]Price
	queue  []string
	wake   chan struct{}
}

func (w *window) put(p Price) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, waits := w.newest[p.Product]; !waits {
		w.queue = append(w.queue, p.Product)
	}
	w.newest[p.Product] = p
	select {
	case w.wake <- struct{}{}:
	default: // it is awake already
	}
}

func (w *window) take() (Price, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.queue) == 0 {
		return Price{}, false
	}
	p := w.newest[w.queue[0]]
	delete(w.newest, p.Product)
	w.queue = w.queue[1:]
	return p, true
}

func (w *window) run(show func(Price)) {
	for range w.wake {
		for p, ok := w.take(); ok; p, ok = w.take() {
			show(p)
		}
	}
}

func Run(in <-chan Price, shows ...func(Price)) {
	var wg sync.WaitGroup
	var windows []*window
	for _, show := range shows {
		w := &window{newest: map[string]Price{}, wake: make(chan struct{}, 1)}
		windows = append(windows, w)
		wg.Go(func() { w.run(show) })
	}
	for p := range in {
		for _, w := range windows {
			w.put(p)
		}
	}
	for _, w := range windows {
		close(w.wake)
	}
	wg.Wait()
}
