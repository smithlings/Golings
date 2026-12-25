// A shop that buys and sells gold has a display in its window. A program sends the prices, and the
// display shows one at a time.
//
// This exercise comes in three stages. The runner shows the next one once the tests of the
// present one pass, and tells you how many lines you changed. Write stage 1 the way you
// would at work, without guessing what comes next.
//
// Done when:
//
//   - Run(in, show) calls show for every Price that comes from in, in the order in which they come.
//   - show takes as long as the display needs. It is never called again before it has returned.
//   - Run returns when in is closed and the last price has been shown.
//   - Stages 2 and 3 follow.
package ticker

import "sync"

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
