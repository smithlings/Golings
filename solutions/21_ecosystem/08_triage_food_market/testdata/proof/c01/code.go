package c01

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func (m *Market) SendOrders(ctx context.Context) error {
	var g errgroup.Group
	for _, stall := range m.stalls {
		g.Go(func() error {
			if err := m.mail(ctx, stall, m.ordersFor(stall)); err != nil {
				return fmt.Errorf("orders for %s: %w", stall, err)
			}
			return nil
		})
	}
	return g.Wait()
}
