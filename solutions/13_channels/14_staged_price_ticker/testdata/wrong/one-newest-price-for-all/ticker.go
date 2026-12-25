// Wrong: the displays take turns with one queue, so each price reaches only one of them.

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
	free := make(chan Price)
	var wg sync.WaitGroup
	for _, show := range shows {
		wg.Go(func() {
			for p := range free {
				show(p)
			}
		})
	}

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
	wg.Wait()
}
