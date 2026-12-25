package c10

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct{ db *sql.DB }

func (s *Store) Enter(ctx context.Context, card string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = s.db.ExecContext(ctx, "INSERT INTO visits (card) VALUES (?)", card)
	if err != nil {
		return fmt.Errorf("record visit of %s: %w", card, err)
	}
	_, err = tx.ExecContext(ctx, "UPDATE passes SET entries = entries - 1 WHERE card = ?", card)
	if err != nil {
		return fmt.Errorf("use pass %s: %w", card, err)
	}
	return tx.Commit()
}
