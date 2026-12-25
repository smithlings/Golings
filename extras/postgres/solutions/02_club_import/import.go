// A sports club gets its new members as a list, a few hundred at a time. Now and then a row is
// bad: a card number that somebody has already, or a name that is missing. The tables have
// constraints for that. The office wants the good rows stored and a note about each bad one.
//
// The import is one transaction, so that a crash in the middle leaves no half of a list. The
// code below did this for years with SQLite, and a colleague has moved it to Postgres.
//
// The table, as the tests create it:
//
//	CREATE TABLE members (
//		card int  CONSTRAINT one_member_per_card UNIQUE,
//		name text CONSTRAINT name_given CHECK (name <> '')
//	);
//
// An error whose code starts with 23 means that a constraint refused the row. The README of the
// pack says more about errors and shows the names of pgx (extras/postgres/README.md).
//
// Ask yourself: In which state is the transaction after a statement has failed?
//
// Done when:
//
//   - Import stores each Member whom no constraint refuses, and returns one Refused for each of
//     the others, in the order of the list: its line, from 1 on, and the name of the constraint.
//     This is so too when another office adds a member while the import runs.
//   - Of two rows with the same card in one list, the first counts.
//   - Any other error ends the import. Import returns it and stores nothing.
//   - The list is stored at one moment. Nobody sees a part of it, and nothing is stored when ctx
//     ends before Import is ready.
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
	if !ok || !strings.HasPrefix(refusal.Code, "23") {
		return "", false
	}
	return refusal.ConstraintName, true
}
