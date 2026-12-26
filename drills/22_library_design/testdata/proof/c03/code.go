package c03

import (
	"context"
	"fmt"
)

func (s *Store) Total(ctx context.Context, ids []int) (int, error) {
	total := 0
	for _, id := range ids {
		cents, err := s.Price(ctx, id)
		if err != nil {
			return 0, fmt.Errorf("price of %d: %w", id, err)
		}
		total += cents
	}
	return total, nil
}

type Store struct {
	Price func(ctx context.Context, id int) (int, error)
}
