// I AM NOT DONE

// When two statements must both happen or neither, run them in a
// transaction. Without one, a failure halfway leaves the data half-changed.
//
// db.BeginTx starts one and returns a *sql.Tx. Its Commit keeps the work
// and its Rollback throws it away; a Rollback after a successful Commit
// does nothing (it returns sql.ErrTxDone, which you ignore). A transaction
// that is neither committed nor rolled back keeps its connection.
//
// Inside the transaction, send every statement through tx. A statement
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
