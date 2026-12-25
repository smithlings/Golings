package c07

import (
	"context"
	"fmt"
)

func (s *Store) Positions(ctx context.Context, ferries [4]string) (map[string]string, error) {
	places := make(map[string]string)
	for _, ferry := range ferries {
		place, err := s.Position(ctx, ferry)
		if err != nil {
			return nil, fmt.Errorf("position of %s: %w", ferry, err)
		}
		places[ferry] = place
	}
	return places, nil
}

type Store struct {
	Position func(ctx context.Context, ferry string) (string, error)
}
