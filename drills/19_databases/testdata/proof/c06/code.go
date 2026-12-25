package c06

import (
	"context"
	"maps"
	"slices"
)

func (s *Store) Stock(ctx context.Context, ids []int) (map[int]int, error) {
	stock := make(map[int]int, len(ids))
	for part := range slices.Chunk(ids, 500) {
		found, err := s.stockOf(ctx, part)
		if err != nil {
			return nil, err
		}
		maps.Copy(stock, found)
	}
	return stock, nil
}

type Store struct {
	stockOf func(ctx context.Context, ids []int) (map[int]int, error)
}
