// Sound: sends all rows in one batch. ON CONFLICT finds the known cards, so no statement fails.

package clubimport

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Member is one row of the list.
type Member struct {
	Card int
	Name string
}

// Refused is a row that is not in the club, and why.
type Refused struct {
	Line int
	Rule string // the name of the constraint
}

// Import stores the members of the list and returns those it could not store.
func Import(ctx context.Context, pool *pgxpool.Pool, list []Member) ([]Refused, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, m := range list {
		if m.Name != "" {
			batch.Queue("INSERT INTO members (card, name) VALUES ($1, $2) ON CONFLICT (card) DO NOTHING", m.Card, m.Name)
		}
	}
	results := tx.SendBatch(ctx, batch)
	var refused []Refused
	for i, m := range list {
		if m.Name == "" {
			refused = append(refused, Refused{Line: i + 1, Rule: "name_given"})
			continue
		}
		tag, err := results.Exec()
		if err != nil {
			results.Close()
			return nil, fmt.Errorf("import line %d: %w", i+1, err)
		}
		if tag.RowsAffected() == 0 {
			refused = append(refused, Refused{Line: i + 1, Rule: "one_member_per_card"})
		}
	}
	if err := results.Close(); err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	return refused, nil
}
