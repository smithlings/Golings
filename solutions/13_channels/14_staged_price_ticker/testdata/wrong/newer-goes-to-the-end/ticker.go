// Wrong: a newer price goes to the end of the queue, so a product that changes all the time loses its place.

package ticker

import (
	"slices"
	"sync"
)

// Price is what the shop pays for one gram. Product is never empty. Cents is 0 for what the shop
// does not buy today.
type Price struct {
	Product string
	Cents   int
}

// Run shows the prices from in on each display. It always takes the next price at once.
func Run(in <-chan Price, shows ...func(Price)) {
	var wg sync.WaitGroup
	var displays []chan Price
	for _, show := range shows {
		c := make(chan Price)
		displays = append(displays, c)
		wg.Go(func() { runOne(c, show) })
	}
	for p := range in {
		for _, c := range displays {
			c <- p
		}
	}
	for _, c := range displays {
		close(c)
	}
	wg.Wait()
}

// runOne shows the newest price of each product on one display.
func runOne(in <-chan Price, show func(Price)) {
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
			queue = append(slices.DeleteFunc(queue, func(q string) bool { return q == p.Product }), p.Product)
			newest[p.Product] = p
		case out <- next:
			delete(newest, next.Product)
			queue = queue[1:]
		}
	}
	close(free)
	<-done
}
