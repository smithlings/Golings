package c05

import (
	"context"
	"fmt"
)

func (s *Store) Import(ctx context.Context, seeds []Seed) error {
	for i, seed := range seeds {
		if err := s.Insert(ctx, seed); err != nil {
			return fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	return nil
}

type Seed struct {
	Name  string
	Cents int
}

type Store struct {
	Insert func(ctx context.Context, seed Seed) error
}
