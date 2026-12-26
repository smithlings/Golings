package c09

import (
	"context"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

func (m *Market) CountOffers(ctx context.Context) (int64, error) {
	var total atomic.Int64
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	var visit func(name string) error
	visit = func(name string) error {
		page, err := m.page(ctx, name)
		if err != nil {
			return err
		}
		total.Add(int64(len(page.Offers)))
		for _, sub := range page.Groups {
			g.Go(func() error { return visit(sub) })
		}
		return nil
	}
	g.Go(func() error { return visit("all") })
	err := g.Wait()
	return total.Load(), err
}
