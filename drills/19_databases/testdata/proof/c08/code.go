package c08

import (
	"context"
	"database/sql"
)

func (s *Store) SetBags(ctx context.Context, id, bags int) error {
	var err error
	for range 3 {
		_, err = s.db.ExecContext(ctx, "UPDATE seeds SET bags = ? WHERE id = ?", bags, id)
		if err == nil {
			return nil
		}
	}
	return err
}

type Store struct{ db *sql.DB }
