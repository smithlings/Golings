package c05

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func (m *Market) Refresh(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return m.loadPrices(ctx) })

	g.SetLimit(4) // from here on: the photos
	for _, stall := range m.stalls {
		g.Go(func() error { return m.loadPhoto(ctx, stall) })
	}
	return g.Wait()
}
