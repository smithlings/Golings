// Wrong: the mutex is held while show runs, and the sender waits for it.

package ticker

import "sync"

type Price struct {
	Product string
	Cents   int
}

func Run(in <-chan Price, shows ...func(Price)) {
	show := shows[0]
	var mu sync.Mutex
	newest := map[string]Price{}
	var queue []string
	wake := make(chan struct{}, 1)
	var wg sync.WaitGroup
	wg.Go(func() {
		for range wake {
			mu.Lock()
			for len(queue) > 0 {
				p := newest[queue[0]]
				delete(newest, queue[0])
				queue = queue[1:]
				show(p)
			}
			mu.Unlock()
		}
	})
	for p := range in {
		mu.Lock()
		if _, ok := newest[p.Product]; !ok {
			queue = append(queue, p.Product)
		}
		newest[p.Product] = p
		mu.Unlock()
		select {
		case wake <- struct{}{}:
		default:
		}
	}
	close(wake)
	wg.Wait()
}
