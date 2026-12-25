// Wrong: in stays closed and is ready each time, so the loop goes round without waiting.

package ticker

type Price struct {
	Product string
	Cents   int
}

func Run(in <-chan Price, shows ...func(Price)) {
	show := shows[0]
	free, done := make(chan Price), make(chan struct{})
	go func() {
		defer close(done)
		for p := range free {
			show(p)
		}
	}()
	newest := map[string]Price{}
	var queue []string
	open := true
	for open || len(queue) > 0 {
		var out chan Price
		var next Price
		if len(queue) > 0 {
			out, next = free, newest[queue[0]]
		}
		select {
		case p, ok := <-in:
			if !ok {
				open = false
				continue // in stays closed and is always ready: a busy loop
			}
			if _, w := newest[p.Product]; !w {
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
