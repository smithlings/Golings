// Wrong: stops at the first bad row and commits what came before it.

package clubimport

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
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
		_, err := tx.Exec(ctx, "INSERT INTO members (card, name) VALUES ($1, $2)", m.Card, m.Name)
		if rule, ok := constraint(err); ok {
			refused = append(refused, Refused{Line: i + 1, Rule: rule})
			break
		}
		if err != nil {
			return nil, fmt.Errorf("import line %d: %w", i+1, err)
		}
	}
	if err := tx.Commit(ctx); err != nil && !errors.Is(err, pgx.ErrTxCommitRollback) {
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
