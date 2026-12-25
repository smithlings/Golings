package c01

import "sync"

func Merge(stations []<-chan Reading) <-chan Reading {
	out := make(chan Reading)
	var wg sync.WaitGroup
	for _, station := range stations {
		wg.Go(func() {
			for r := range station {
				out <- r
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

type Reading struct {
	Station string
	Unix    int64
	Celsius float64
}
