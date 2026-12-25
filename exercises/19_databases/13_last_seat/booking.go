// I AM NOT DONE

// Two people press "Book" at the same moment, and one seat is left. Both
// requests read "1 seat left", and both take it. The check was right when it
// ran and wrong by the time its answer was used. More servers make this more
// likely.
//
// A database that lets only one of them through may tell the other to try
// again. SQLite does this with a *sqlite.Error, and Code() gives the number:
//
//	5    busy: another connection is writing
//	517  busy: what this transaction read has changed since (in WAL mode,
//	     which the tests use)
//	2067 a UNIQUE constraint failed
//
// The low 8 bits are the kind of error and the rest is detail. There are more
// busy codes than these two, so compare the low 8 bits: 517&0xff is 5. Other
// databases call the second one a serialization error. A busy error goes away
// by itself. A failed constraint comes back every time. In WAL mode, others can
// read while one connection writes.
//
// The code below was written by a colleague. It works in a demo with one
// user. It has four faults: it can sell a seat twice; it retries errors that
// never go away; it stops retrying errors that do go away; and it ignores ctx
// while it waits.
//
// Ask yourself: Between the read and the write, what can another server do?
//
// Done when: Book never sells more seats than a show has, also when other
// servers use the same database.
//   - It returns ErrSoldOut when no seat is left, and ErrNoShow when there is
//     no such show.
//   - A busy database is tried again, with a pause before each new try, until
//     the booking is decided or ctx ends. Any other error is returned after
//     one try.
//   - When ctx ends, Book returns at once, also from a pause, with an error
//     wrapping ctx.Err(). But if the booking is already committed by then, it
//     returns nil, because the customer has the seat.
//   - The two tables change together or not at all: another server never sees
//     a seat gone without its booking. A booking that fails changes nothing
//     and leaves no connection in use.
//
// Book tries for as long as ctx allows, so a caller should give it a deadline.
// SQLite can also wait a little by itself: the statement PRAGMA busy_timeout = 1000
// sets an option of the connection, here a wait of up to a second. A program
// would set that too. The tests leave it at 0, so that every busy error
// reaches Book.
package lastseat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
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

// Book books one seat at a show for a customer.
func Book(ctx context.Context, db *sql.DB, show int64, customer string) error {
	var err error
	for range 3 {
		err = tryBook(ctx, db, show, customer)
		if err == nil || errors.Is(err, ErrSoldOut) {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("book show %d: %w", show, err)
}

func tryBook(ctx context.Context, db *sql.DB, show int64, customer string) error {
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
