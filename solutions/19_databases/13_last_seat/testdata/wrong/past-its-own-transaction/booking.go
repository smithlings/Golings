// Wrong: sends a statement through db while its own transaction is open. That takes a second connection, which waits for the lock of the first until ctx ends.

package lastseat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"modernc.org/sqlite"
)

var (
	// ErrSoldOut means that the show has no free seat.
	ErrSoldOut = errors.New("sold out")
	// ErrNoShow means that no show has this id.
	ErrNoShow = errors.New("no such show")
)

// The tables, as the tests create them. A customer books a show once.
//
//	CREATE TABLE shows (
//		id         INTEGER PRIMARY KEY,
//		seats_left INTEGER NOT NULL
//	);
//	CREATE TABLE bookings (
//		show_id  INTEGER NOT NULL REFERENCES shows (id),
//		customer TEXT NOT NULL,
//		UNIQUE (show_id, customer)
//	);

// sqliteBusy is SQLITE_BUSY. The low 8 bits of a code are its kind.
const sqliteBusy = 5

// Book books one seat at a show for a customer. It retries until ctx ends.
func Book(ctx context.Context, db *sql.DB, show int64, customer string) error {
	pause := 5 * time.Millisecond
	for {
		err := tryBook(ctx, db, show, customer)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("book show %d: %w", show, ctx.Err())
		}
		if !busy(err) {
			return fmt.Errorf("book show %d: %w", show, err)
		}

		// A random part keeps rivals from coming back together.
		select {
		case <-time.After(pause/2 + rand.N(pause/2)):
		case <-ctx.Done():
			return fmt.Errorf("book show %d: %w (last error: %v)", show, ctx.Err(), err)
		}
		pause = min(2*pause, 500*time.Millisecond)
	}
}

func tryBook(ctx context.Context, db *sql.DB, show int64, customer string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// The check and the change are one statement, so nothing fits between.
	res, err := tx.ExecContext(ctx, "UPDATE shows SET seats_left = seats_left - 1 WHERE id = ? AND seats_left > 0", show)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		var exists bool
		err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM shows WHERE id = ?)", show).Scan(&exists)
		if err != nil {
			return err
		}
		if !exists {
			return ErrNoShow
		}
		return ErrSoldOut
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO bookings (show_id, customer) VALUES (?, ?)", show, customer); err != nil {
		return err
	}
	return tx.Commit()
}

// busy reports whether err goes away by itself.
func busy(err error) bool {
	e, ok := errors.AsType[*sqlite.Error](err)
	return ok && e.Code()&0xff == sqliteBusy
}
