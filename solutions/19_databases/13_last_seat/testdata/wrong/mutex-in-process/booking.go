// Wrong: a mutex guards the check, and a second server does not see it.

package lastseat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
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

// booking lets one Book at a time through.
var booking sync.Mutex

// Book books one seat at a show for a customer.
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
	booking.Lock()
	defer booking.Unlock()
	var left int
	err := db.QueryRowContext(ctx, "SELECT seats_left FROM shows WHERE id = ?", show).Scan(&left)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoShow
	}
	if err != nil {
		return err
	}
	if left == 0 {
		return ErrSoldOut
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE shows SET seats_left = ? WHERE id = ?", left-1, show); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO bookings (show_id, customer) VALUES (?, ?)", show, customer); err != nil {
		return err
	}
	return tx.Commit()
}

// busy reports whether err goes away by itself.
func busy(err error) bool {
	e, ok := errors.AsType[*sqlite.Error](err)
	return ok && e.Code()&0xff == sqliteBusy
}
