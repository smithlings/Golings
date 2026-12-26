// Sound: writes SAVEPOINT and ROLLBACK TO itself, and lets ON CONFLICT find the duplicates.

package clubimport

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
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

	var refused []Refused
	for i, m := range list {
		if _, err := tx.Exec(ctx, "SAVEPOINT row"); err != nil {
			return nil, fmt.Errorf("import line %d: %w", i+1, err)
		}
		tag, err := tx.Exec(ctx, "INSERT INTO members (card, name) VALUES ($1, $2) ON CONFLICT (card) DO NOTHING", m.Card, m.Name)
		if err == nil && tag.RowsAffected() == 0 {
			refused = append(refused, Refused{Line: i + 1, Rule: "one_member_per_card"})
			continue
		}
		if rule, ok := constraint(err); ok {
			if _, err := tx.Exec(ctx, "ROLLBACK TO row"); err != nil {
				return nil, fmt.Errorf("import line %d: %w", i+1, err)
			}
			refused = append(refused, Refused{Line: i + 1, Rule: rule})
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("import line %d: %w", i+1, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("import: %w", err)
	}
	return refused, nil
}

// constraint returns the name of the constraint that refused a row.
func constraint(err error) (name string, ok bool) {
	refusal, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || !strings.HasPrefix(refusal.Code, "23") {
		return "", false
	}
	return refusal.ConstraintName, true
}
