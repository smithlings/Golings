package c04

import (
	"context"
	"fmt"
)

func (s *Store) BoardingList(ctx context.Context, tickets []Ticket) ([]string, error) {
	lines := make([]string, 0, len(tickets))
	for _, t := range tickets {
		p, err := s.Passenger(ctx, t.PassengerID)
		if err != nil {
			return nil, fmt.Errorf("ticket %s: %w", t.Code, err)
		}
		lines = append(lines, t.Code+" "+p.Name)
	}
	return lines, nil
}

type Ticket struct{ Code, PassengerID string }

type Passenger struct{ Name string }

type Store struct {
	Passenger func(ctx context.Context, id string) (Passenger, error)
}
