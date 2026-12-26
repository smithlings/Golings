// Wrong: takes every error of a row for a refusal.

package clubimport

import (
	"context"
	"errors"
	"fmt"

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
		err := insert(ctx, tx, m)
		if rule, ok := constraint(err); ok {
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

// insert stores one member. When that fails, tx can still be used: Begin on a
// transaction sets a savepoint, and Rollback goes back to it.
func insert(ctx context.Context, tx pgx.Tx, m Member) error {
	point, err := tx.Begin(ctx)
	if err != nil {
		return err
	}
	if _, err := point.Exec(ctx, "INSERT INTO members (card, name) VALUES ($1, $2)", m.Card, m.Name); err != nil {
		return errors.Join(err, point.Rollback(ctx))
	}
	return point.Commit(ctx)
}

// constraint returns the name of the constraint that refused a row.
func constraint(err error) (name string, ok bool) {
	refusal, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return "", false
	}
	return refusal.ConstraintName, true
}
