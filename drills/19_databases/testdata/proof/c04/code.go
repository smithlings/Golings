package c04

import (
	"context"
	"errors"
	"sync"
)

func (s *Store) Prices(ctx context.Context, ids []int) ([]int, error) {
	prices := make([]int, len(ids))
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() {
			prices[i], errs[i] = s.Price(ctx, id)
		})
	}
	wg.Wait()
	return prices, errors.Join(errs...)
}

type Store struct {
	Price func(ctx context.Context, id int) (int, error)
}
