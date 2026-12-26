// Forty allotment clubs use the same program for their garden plots. Each club has it on
// computers of its own, with a database of its own. When a new version needs another table or
// column, nobody is there to type SQL. So the program carries a list of steps, and brings
// the database up to date each time it starts. Such steps are called migrations:
//
//	ALTER TABLE tools ADD COLUMN broken INTEGER NOT NULL DEFAULT 0
//
// CREATE TABLE IF NOT EXISTS may run at each start, and most other steps may not. Some clubs
// skip two versions, so each database can be behind by a different number of steps.
//
// This exercise comes in three stages. Each stage adds tests, and the runner shows the next
// one only once the current one passes. After each stage it prints how many lines you changed,
// next to what the reference changed. Write stage 1 the way you would at work, without
// guessing what comes next.
//
// The steps have the numbers 1, 2, 3 and so on, without a gap. A new version adds steps only at
// the end. A step that has run somewhere is never changed again. One Step can have several
// statements. Its SQL goes to the database in one piece, because there can be a semicolon
// in a text or in a trigger.
//
// db is a SQLite database, opened so that a transaction locks it for writing as soon as it
// begins. A second writer waits for up to five seconds.
//
// Done when: Migrate brings the database up to date.
//
//   - Each Step that this database has not had yet runs, in the order of the list. No step
//     runs twice, also not after a restart or with the longer list of a later version.
//   - if a step fails, the error wraps the one of the database, and its text has the number
//     of the step. The steps before it stay done, because some take a while. The steps after
//     it do not run. Any other error of the database is returned too.
//   - Migrate leaves no transaction open, whatever it returns.
//   - Stages 2 and 3 follow. The runner shows them when you get there.
package migrations

import (
	"context"
	"database/sql"
	"fmt"
)

// Step is one change to the database.
type Step struct {
	Number int
	SQL    string
}

// Migrate runs the steps on db that it has not had yet.
func Migrate(ctx context.Context, db *sql.DB, steps []Step) error {
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_steps (number INTEGER PRIMARY KEY)")
	if err != nil {
		return fmt.Errorf("create schema_steps: %w", err)
	}
	for _, s := range steps {
		if err := run(ctx, db, s); err != nil {
			return fmt.Errorf("step %d: %w", s.Number, err)
		}
	}
	return nil
}

// run does one step and remembers it, unless the database has it already. The transaction
// holds the lock for writing, so no other server can run the step after the question.
func run(ctx context.Context, db *sql.DB, s Step) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var done bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_steps WHERE number = ?)", s.Number).Scan(&done)
	if err != nil || done {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.SQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_steps VALUES (?)", s.Number); err != nil {
		return err
	}
	return tx.Commit()
}
