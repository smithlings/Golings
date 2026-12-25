// When two statements must both happen or neither, run them in a
// transaction. Without one, a failure halfway leaves the data half-changed.
//
// A transaction is a *sql.Tx that you start from the db. It ends in a
// commit, which keeps the work, or a rollback, which throws it away. One
// that is neither committed nor rolled back keeps its connection.
//
// Inside the transaction, send every statement through the tx. A statement
// sent through db runs outside the transaction.
//
// Done when:
//
//   - Transfer moves the credits.
//   - It returns an error when the sender has too little, when either student
//     has no wallet, and when credits is below 1.
//   - A transfer that fails leaves every balance unchanged and no connection
//     in use.
package transactions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Transfer moves credits between two student wallets. The table has a
// CHECK (balance >= 0), so overdrawing fails at the database.
func Transfer(ctx context.Context, db *sql.DB, from, to string, credits int) error {
	if credits < 1 {
		return fmt.Errorf("transfer %d credits: want at least 1", credits)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := change(ctx, tx, to, credits); err != nil {
		return fmt.Errorf("credit %s: %w", to, err)
	}
	if err := change(ctx, tx, from, -credits); err != nil {
		return fmt.Errorf("debit %s: %w", from, err)
	}
	return tx.Commit()
}

// change adds credits, which may be negative, to one wallet. An UPDATE that
// matches no row is not an error to the database, so it counts the rows.
func change(ctx context.Context, tx *sql.Tx, student string, credits int) error {
	res, err := tx.ExecContext(ctx, "UPDATE wallets SET balance = balance + ? WHERE student = ?", credits, student)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("no such wallet")
	}
	return nil
}
