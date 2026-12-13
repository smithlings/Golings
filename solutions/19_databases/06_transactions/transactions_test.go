package transactions

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.ExecContext(t.Context(), `
		CREATE TABLE wallets (student TEXT PRIMARY KEY, balance INTEGER NOT NULL CHECK (balance >= 0));
		INSERT INTO wallets VALUES ('ada', 50), ('linus', 10);`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func balances(t *testing.T, db *sql.DB) (ada, linus int) {
	t.Helper()
	db.QueryRowContext(t.Context(), "SELECT balance FROM wallets WHERE student = 'ada'").Scan(&ada)
	db.QueryRowContext(t.Context(), "SELECT balance FROM wallets WHERE student = 'linus'").Scan(&linus)
	return ada, linus
}

func TestTransfer(t *testing.T) {
	db := newDB(t)
	if err := Transfer(t.Context(), db, "ada", "linus", 20); err != nil {
		t.Fatalf("Transfer 20 from ada: %v", err)
	}
	if ada, linus := balances(t, db); ada != 30 || linus != 30 {
		t.Errorf("balances = ada %d, linus %d; want 30 and 30", ada, linus)
	}
}

func TestTransferOverdraft(t *testing.T) {
	db := newDB(t)
	if err := Transfer(t.Context(), db, "linus", "ada", 25); err == nil {
		t.Fatal("Transfer of 25 from a wallet of 10 returned no error")
	}
	if ada, linus := balances(t, db); ada != 50 || linus != 10 {
		t.Errorf("after a failed transfer, balances = ada %d, linus %d; want 50 and 10 unchanged: use a transaction", ada, linus)
	}
	if inUse := db.Stats().InUse; inUse != 0 {
		t.Errorf("%d connection(s) still in use: a transaction that is never rolled back holds its connection", inUse)
	}
}
