package c07

import "sync"

func FeedAll(tanks []string, feed func(tank string)) {
	next := make(chan string)
	var wg sync.WaitGroup
	for range 3 {
		go func() {
			for tank := range next {
				feed(tank)
				wg.Done()
			}
		}()
	}
	for _, tank := range tanks {
		wg.Add(1)
		next <- tank
	}
	wg.Wait()
}
