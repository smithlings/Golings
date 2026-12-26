// Wrong: an UPDATE that matches no wallet counts as success, so the credits vanish.

package transactions

import (
	"context"
	"database/sql"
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
	_ = n
	return nil
}
