// Wrong: a price of 0 that waits counts as no price, so its product stands in the queue twice.

package ticker

import "sync"

type Price struct {
	Product string
	Cents   int
}

func Run(in <-chan Price, shows ...func(Price)) {
	var wg sync.WaitGroup
	outs := make([]chan Price, len(shows))
	for i, show := range shows {
		outs[i] = make(chan Price)
		wg.Go(func() { one(outs[i], show) })
	}
	for p := range in {
		for _, c := range outs {
			c <- p
		}
	}
	for _, c := range outs {
		close(c)
	}
	wg.Wait()
}

func one(in <-chan Price, show func(Price)) {
	free, done := make(chan Price), make(chan struct{})
	go func() {
		defer close(done)
		for p := range free {
			show(p)
		}
	}()
	newest := map[string]int{}
	var queue []string
	for in != nil || len(queue) > 0 {
		var out chan Price
		var next Price
		if len(queue) > 0 {
			out, next = free, Price{queue[0], newest[queue[0]]}
		}
		select {
		case p, ok := <-in:
			if !ok {
				in = nil
				continue
			}
			if newest[p.Product] == 0 {
				queue = append(queue, p.Product)
			}
			newest[p.Product] = p.Cents
		case out <- next:
			delete(newest, next.Product)
			queue = queue[1:]
		}
	}
	close(free)
	<-done
}
