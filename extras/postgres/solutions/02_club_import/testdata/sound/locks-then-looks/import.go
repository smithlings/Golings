// Sound: locks the table against other writers, then sorts out the known cards itself.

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

	// Others can read, and whoever wants to add a member waits for the commit.
	if _, err := tx.Exec(ctx, "LOCK TABLE members IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	rows, _ := tx.Query(ctx, "SELECT card FROM members")
	cards, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	taken := map[int]bool{}
	for _, c := range cards {
		taken[c] = true
	}
	var refused []Refused
	for i, m := range list {
		if taken[m.Card] || m.Name == "" {
			rule := "name_given"
			if m.Name != "" {
				rule = "one_member_per_card"
			}
			refused = append(refused, Refused{Line: i + 1, Rule: rule})
			continue
		}
		taken[m.Card] = true
		if _, err := tx.Exec(ctx, "INSERT INTO members (card, name) VALUES ($1, $2)", m.Card, m.Name); err != nil {
			return nil, fmt.Errorf("import line %d: %w", i+1, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	return refused, nil
}
