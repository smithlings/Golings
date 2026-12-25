// Sound: each call of show has a short goroutine of its own, and the loop starts the next one when it is back.

package ticker

import "sync"

type Price struct {
	Product string
	Cents   int
}

// One loop per display; each show runs in a short goroutine that reports back.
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
	var waiting []Price
	idle := make(chan struct{}, 1)
	busy := false
	for in != nil || busy || len(waiting) > 0 {
		if !busy && len(waiting) > 0 {
			p := waiting[0]
			waiting, busy = waiting[1:], true
			go func() { show(p); idle <- struct{}{} }()
		}
		select {
		case p, ok := <-in:
			if !ok {
				in = nil
				continue
			}
			found := false
			for i := range waiting {
				if waiting[i].Product == p.Product {
					waiting[i], found = p, true
				}
			}
			if !found {
				waiting = append(waiting, p)
			}
		case <-idle:
			busy = false
		}
	}
}
