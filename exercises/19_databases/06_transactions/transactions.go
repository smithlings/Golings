// I AM NOT DONE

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
