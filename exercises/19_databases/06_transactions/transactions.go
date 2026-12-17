// I AM NOT DONE

// When two statements must both happen or neither, run them in a
// transaction. Without one, a failure halfway leaves the data half-changed.
//
//	tx, err := db.BeginTx(ctx, nil)
//	if err != nil { return err }
//	defer tx.Rollback() // undoes everything unless Commit ran first
//	if _, err := tx.ExecContext(ctx, ...); err != nil { return err }
//	if _, err := tx.ExecContext(ctx, ...); err != nil { return err }
//	return tx.Commit()
//
// The deferred Rollback throws the work away on every early return. After
// a successful Commit it does nothing (it returns sql.ErrTxDone, which you
// ignore). Inside the transaction, send every statement through tx. A
// statement sent through db runs outside the transaction.
//
// TODO:
//  1. Run the exercise: a failed transfer still credits the receiver, so
//     credits appear out of nowhere.
//  2. Run both updates in one transaction, with a deferred Rollback and a
//     Commit at the end.
//
// Ask yourself: What happens to the first statement if the second one fails?
package transactions

import (
	"context"
	"database/sql"
	"fmt"
)

// Transfer moves credits between two student wallets. The table has a
// CHECK (balance >= 0), so overdrawing fails at the database.
func Transfer(ctx context.Context, db *sql.DB, from, to string, credits int) error {
	_, err := db.ExecContext(ctx, "UPDATE wallets SET balance = balance + ? WHERE student = ?", credits, to)
	if err != nil {
		return fmt.Errorf("credit %s: %w", to, err)
	}
	_, err = db.ExecContext(ctx, "UPDATE wallets SET balance = balance - ? WHERE student = ?", credits, from)
	if err != nil {
		return fmt.Errorf("debit %s: %w", from, err)
	}
	return nil
}
