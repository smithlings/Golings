package c01

import (
	"context"
	"fmt"
)

func (s *Store) Lines(ctx context.Context, orders []Order) ([]string, error) {
	var lines []string
	for _, o := range orders {
		line, err := s.line(ctx, o)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func (s *Store) line(ctx context.Context, o Order) (string, error) {
	c, err := s.Customer(ctx, o.CustomerID)
	if err != nil {
		return "", fmt.Errorf("order %d: %w", o.ID, err)
	}
	return fmt.Sprintf("%s: %d bags", c.Name, o.Bags), nil
}

type Order struct{ ID, CustomerID, Bags int }

type Customer struct{ Name string }

type Store struct {
	Customer func(ctx context.Context, id int) (Customer, error)
}
