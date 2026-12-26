package c08

import "sync"

type Page struct {
	Bikes int
	Price int
}

func LoadPage(bikes, price func() (int, error)) (Page, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var page Page
	var err error
	wg.Go(func() {
		n, e := bikes()
		mu.Lock()
		defer mu.Unlock()
		page.Bikes, err = n, e
	})
	wg.Go(func() {
		cents, e := price()
		mu.Lock()
		defer mu.Unlock()
		page.Price, err = cents, e
	})
	wg.Wait()
	return page, err
}
