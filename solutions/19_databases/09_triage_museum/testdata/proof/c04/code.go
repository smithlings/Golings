package c04

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) Greeting(ctx context.Context, card string) (string, error) {
	name, err := s.memberName(ctx, card)
	if errors.Is(err, sql.ErrNoRows) {
		return "We do not know this card. Please ask at the desk.", nil
	}
	if err != nil {
		return "", err
	}
	return "Welcome, " + name, nil
}
