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
		INSERT INTO wallets VALUES ('ada', 50), ('linus', 10), ('frozen', 5);
		CREATE TRIGGER frozen_wallet BEFORE UPDATE ON wallets
		WHEN NEW.student = 'frozen'
		BEGIN SELECT RAISE(ABORT, 'wallet is frozen'); END;`)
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
		t.Errorf("after a failed transfer, balances = ada %d, linus %d; want 50 and 10 unchanged", ada, linus)
	}
	if inUse := db.Stats().InUse; inUse != 0 {
		t.Errorf("%d connection(s) still in use: a transaction that is never rolled back holds its connection", inUse)
	}
}

// The frozen wallet refuses every update, so a transfer to it fails on the
// second statement and a transfer from it fails on the first, whichever
// order the statements run in.
func TestTransferFrozen(t *testing.T) {
	for _, tc := range []struct{ from, to string }{{"ada", "frozen"}, {"frozen", "ada"}} {
		db := newDB(t)
		if err := Transfer(t.Context(), db, tc.from, tc.to, 5); err == nil {
			t.Fatalf("Transfer from %s to %s returned no error", tc.from, tc.to)
		}
		if ada, linus := balances(t, db); ada != 50 || linus != 10 {
			t.Errorf("after a failed transfer from %s to %s, balances = ada %d, linus %d; want 50 and 10 unchanged", tc.from, tc.to, ada, linus)
		}
		if inUse := db.Stats().InUse; inUse != 0 {
			t.Errorf("%d connection(s) still in use after a failed transfer", inUse)
		}
	}
}

func TestTransferRefused(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		credits  int
	}{
		{"ada", "nobody", 10},
		{"nobody", "ada", 10},
		{"ada", "linus", 0},
		{"ada", "linus", -5},
	} {
		db := newDB(t)
		if err := Transfer(t.Context(), db, tc.from, tc.to, tc.credits); err == nil {
			t.Errorf("Transfer of %d from %s to %s returned no error", tc.credits, tc.from, tc.to)
		}
		if ada, linus := balances(t, db); ada != 50 || linus != 10 {
			t.Errorf("after a refused transfer of %d from %s to %s, balances = ada %d, linus %d; want 50 and 10 unchanged", tc.credits, tc.from, tc.to, ada, linus)
		}
		if inUse := db.Stats().InUse; inUse != 0 {
			t.Errorf("%d connection(s) still in use after a refused transfer", inUse)
		}
	}
}
