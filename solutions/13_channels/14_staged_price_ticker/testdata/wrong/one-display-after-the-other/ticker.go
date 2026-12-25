// Wrong: one goroutine calls all displays, so the slowest sets the speed.

package ticker

import "sync"

// Price is what the shop pays for one gram. Product is never empty. Cents is 0 for what the shop
// does not buy today.
type Price struct {
	Product string
	Cents   int
}

// Run shows the newest price of each product. It always takes the next price from in at once.
func Run(in <-chan Price, shows ...func(Price)) {
	show := func(p Price) {
		var wg sync.WaitGroup
		for _, f := range shows {
			wg.Go(func() { f(p) })
		}
		wg.Wait()
	}
	free := make(chan Price)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for p := range free {
			show(p)
		}
	}()

	newest := map[string]Price{}
	var queue []string // the products in newest, the one that has waited longest first
	for in != nil || len(queue) > 0 {
		var out chan Price // nil while nothing waits, and nobody can send to nil
		var next Price
		if len(queue) > 0 {
			out, next = free, newest[queue[0]]
		}
		select {
		case p, ok := <-in:
			if !ok {
				in = nil
				continue
			}
			if _, waits := newest[p.Product]; !waits {
				queue = append(queue, p.Product)
			}
			newest[p.Product] = p
		case out <- next:
			delete(newest, next.Product)
			queue = queue[1:]
		}
	}
	close(free)
	<-done
}
