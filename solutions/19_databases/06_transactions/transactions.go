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
// Ask yourself: What happens to the first statement if the second one fails?
//
// Done when: Transfer moves the credits, and a transfer that fails leaves
// both balances unchanged and no connection in use.
package transactions

import (
	"context"
	"database/sql"
	"fmt"
)

// Transfer moves credits between two student wallets. The table has a
// CHECK (balance >= 0), so overdrawing fails at the database.
func Transfer(ctx context.Context, db *sql.DB, from, to string, credits int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "UPDATE wallets SET balance = balance + ? WHERE student = ?", credits, to)
	if err != nil {
		return fmt.Errorf("credit %s: %w", to, err)
	}
	_, err = tx.ExecContext(ctx, "UPDATE wallets SET balance = balance - ? WHERE student = ?", credits, from)
	if err != nil {
		return fmt.Errorf("debit %s: %w", from, err)
	}
	return tx.Commit()
}
