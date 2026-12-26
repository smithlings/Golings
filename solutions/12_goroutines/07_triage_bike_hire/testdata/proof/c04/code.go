package c04

import "sync"

type Page struct {
	Bikes int
	Price int
}

func LoadPage(bikes, price func() (int, error)) (Page, error) {
	var page Page
	var err error
	var wg sync.WaitGroup
	wg.Go(func() { page.Bikes, err = bikes() })
	wg.Go(func() { page.Price, err = price() })
	wg.Wait()
	return page, err
}
