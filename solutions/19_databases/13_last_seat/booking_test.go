package lastseat

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"modernc.org/sqlite"
)

// ownLock is set when Book, alone with the database, waits for a lock. Only Book can hold it,
// and the other tests would wait for it for more than a minute.
var ownLock bool

func TestOneCustomer(t *testing.T) {
	path := newFile(t, 1)
	synctest.Test(t, func(t *testing.T) {
		db := open(t, path, nil)
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		err := run(t, func() error { return Book(ctx, db, 1, "ada") })
		if err != nil && (errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "database is locked")) {
			ownLock = true
			t.Fatalf("Book(ada): %v. Nobody else is using the database, so Book waits for itself. Does a statement go through db while the transaction is open? The other tests are left out until this one passes", err)
		}
		if err != nil {
			t.Fatalf("Book(ada): %v", err)
		}
		checkTables(t, db, 0, 1)
	})
}

func TestOneSeatTwentyCustomers(t *testing.T) { testRush(t, 1) }

func TestFiveSeatsTwentyCustomers(t *testing.T) { testRush(t, 5) }

func testRush(t *testing.T, seats int) {
	path := newFile(t, seats)
	synctest.Test(t, func(t *testing.T) {
		db := open(t, path, nil)
		// Far more time than 20 bookings need, also with long pauses.
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		errs := make([]error, 20)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range errs {
			errs[i] = errStopped
			wg.Go(func() {
				<-start
				errs[i] = Book(ctx, db, 1, fmt.Sprint("customer ", i))
			})
		}
		close(start)
		wg.Wait()
		if n := db.Stats().InUse; n != 0 {
			t.Fatalf("%d connection(s) still in use after all 20 calls of Book returned, and one with an open transaction keeps the others from writing", n)
		}

		booked := 0
		for i, err := range errs {
			switch {
			case err == nil:
				booked++
			case !errors.Is(err, ErrSoldOut):
				t.Errorf("customer %d got the error %q, want a seat or ErrSoldOut", i, err)
			}
		}
		if booked != seats {
			t.Errorf("Book told %d of 20 customers that they have a seat, want %d", booked, seats)
		}
		checkTables(t, db, 0, seats)
	})
}

// A second server, with its own connection, books the last seat just before
// Book writes for the first time. If Book already holds the write lock by then,
// the second server is refused, and Book has to get the seat.
func TestAnotherServerTakesTheSeat(t *testing.T) {
	path := newFile(t, 1)
	synctest.Test(t, func(t *testing.T) {
		other := open(t, path, nil)
		var once sync.Once
		otherBooked := false
		db := open(t, path, func(stmt string) error {
			if !writes.MatchString(stmt) {
				return nil
			}
			once.Do(func() {
				_, err := other.Exec(`BEGIN IMMEDIATE;
					INSERT INTO bookings VALUES (1, 'other server');
					UPDATE shows SET seats_left = seats_left - 1 WHERE id = 1;
					COMMIT;`)
				otherBooked = err == nil
			})
			return nil
		})
		err := run(t, func() error { return Book(t.Context(), db, 1, "ada") })
		if otherBooked && !errors.Is(err, ErrSoldOut) {
			t.Errorf("another server took the last seat while Book was running, and Book returned %v, want ErrSoldOut", err)
		}
		if !otherBooked && err != nil {
			t.Errorf("Book held the last seat and returned %v, want nil", err)
		}
		checkTables(t, db, 0, 1)
	})
}

func TestPermanentErrorIsTriedOnce(t *testing.T) {
	path := newFile(t, 5)
	synctest.Test(t, func(t *testing.T) {
		inserts := 0
		db := open(t, path, func(stmt string) error {
			if insert.MatchString(stmt) {
				inserts++
			}
			return nil
		})
		if err := run(t, func() error { return Book(t.Context(), db, 1, "ada") }); err != nil {
			t.Fatalf("the first booking for ada: %v", err)
		}
		inserts = 0
		err := run(t, func() error { return Book(t.Context(), db, 1, "ada") })
		if err == nil || errors.Is(err, ErrSoldOut) {
			t.Errorf("a second booking for ada returned %v, want the error of the UNIQUE constraint", err)
		}
		if inserts > 1 {
			t.Errorf("Book sent the same booking %d times after a UNIQUE constraint refused it, want once: it is refused every time", inserts)
		}
		checkTables(t, db, 4, 1)
	})
}

func TestUnknownShow(t *testing.T) {
	path := newFile(t, 1)
	synctest.Test(t, func(t *testing.T) {
		db := open(t, path, nil)
		if err := run(t, func() error { return Book(t.Context(), db, 99, "ada") }); !errors.Is(err, ErrNoShow) {
			t.Errorf("Book for a show that does not exist returned %v, want ErrNoShow", err)
		}
		checkTables(t, db, 1, 0)
	})
}

// The context ends just before one of the writes. The booking must leave no
// trace then, and another server must not see half of it at any moment.
func TestCancelBetweenTheWrites(t *testing.T) {
	for _, tt := range []struct {
		name string
		stmt *regexp.Regexp
	}{{"INSERT", insert}, {"UPDATE", update}} {
		path := newFile(t, 3)
		synctest.Test(t, func(t *testing.T) {
			other := open(t, path, nil)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			db := open(t, path, func(stmt string) error {
				if !writes.MatchString(stmt) {
					return nil
				}
				if left, bookings := counts(t, other); left+bookings != 3 {
					t.Errorf("between two writes of Book, another server sees %d booking(s) and %d of 3 seats left, want both tables to change together", bookings, left)
				}
				if tt.stmt.MatchString(stmt) {
					cancel()
				}
				return nil
			})
			err := run(t, func() error { return Book(ctx, db, 1, "ada") })
			if !errors.Is(err, context.Canceled) {
				t.Errorf("ctx ended just before the %s, and Book returned %v, want an error wrapping context.Canceled", tt.name, err)
			}
			synctest.Wait() // database/sql rolls back in a goroutine of its own
			checkTables(t, db, 3, 0)
		})
	}
}

// The context ends just after the database has committed the booking.
func TestCancelAfterTheCommit(t *testing.T) {
	path := newFile(t, 1)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		db := openWatched(t, path, nil, cancel)
		if err := run(t, func() error { return Book(ctx, db, 1, "ada") }); err != nil {
			t.Errorf("ctx ended just after the booking was committed, and Book returned %v, want nil: the customer has the seat", err)
		}
		synctest.Wait()
		checkTables(t, db, 0, 1)
	})
}

// SQLite has several busy codes. 261 means that another connection is
// recovering the database. That happens now and then in the tests above, but
// not on demand, so the first write of Book gets a made-up error here.
func TestEveryBusyCodeIsTriedAgain(t *testing.T) {
	for _, code := range []int{5, 261, 517} {
		path := newFile(t, 1)
		synctest.Test(t, func(t *testing.T) {
			busy := sqliteError(t, path, code, "database is locked")
			var once sync.Once
			db := open(t, path, func(stmt string) (err error) {
				if writes.MatchString(stmt) {
					once.Do(func() { err = busy })
				}
				return err
			})
			if err := run(t, func() error { return Book(t.Context(), db, 1, "ada") }); err != nil {
				t.Errorf("the database was busy once, with code %d, and Book returned %v, want it to try again", code, err)
				return
			}
			checkTables(t, db, 0, 1)
		})
	}
}

func TestOtherErrorsAreTriedOnce(t *testing.T) {
	for _, tt := range []struct {
		code int
		text string
	}{{8, "attempt to write a readonly database"}, {13, "database or disk is full"}} {
		path := newFile(t, 1)
		synctest.Test(t, func(t *testing.T) {
			broken := sqliteError(t, path, tt.code, tt.text)
			tries := 0
			db := open(t, path, func(stmt string) error {
				if writes.MatchString(stmt) {
					tries++
					return broken
				}
				return nil
			})
			err := run(t, func() error { return Book(t.Context(), db, 1, "ada") })
			if err == nil || errors.Is(err, ErrSoldOut) || errors.Is(err, ErrNoShow) {
				t.Errorf("writing failed with %q, and Book returned %v, want that error", broken, err)
			}
			if tries != 1 {
				t.Errorf("writing failed with %q, and Book tried %d times, want once: only a busy error goes away by itself", broken, tries)
			}
			checkTables(t, db, 1, 0)
		})
	}
}

// sqliteError returns a *sqlite.Error with the given code. The package has no
// way to make one, so this takes a real one and changes a copy of it.
func sqliteError(t *testing.T, path string, code int, message string) error {
	t.Helper()
	defer lock(t, path)()
	_, err := open(t, path, nil).ExecContext(t.Context(), "UPDATE shows SET seats_left = seats_left")
	real, ok := errors.AsType[*sqlite.Error](err)
	if !ok {
		t.Fatalf("writing to a locked database returned %v, want a *sqlite.Error", err)
	}
	made := *real
	fields := reflect.ValueOf(&made).Elem()
	number, text := fields.FieldByName("code"), fields.FieldByName("msg")
	if number.Kind() != reflect.Int || text.Kind() != reflect.String {
		t.Fatal("sqlite.Error has other fields now: this test needs a new way to make an error")
	}
	*(*int)(number.Addr().UnsafePointer()) = code
	*(*string)(text.Addr().UnsafePointer()) = fmt.Sprintf("%s (%d)", message, code)
	if made.Code() != code {
		t.Fatalf("the made-up error has code %d, want %d", made.Code(), code)
	}
	return &made
}

// The lock is held for 4s of the test's clock. That is short enough for a Book
// that pauses only 1ms to stay below the limit of 20000 statements.
func TestBusyIsTriedAgain(t *testing.T) {
	const locked = 4 * time.Second
	path := newFile(t, 1)
	synctest.Test(t, func(t *testing.T) {
		db := open(t, path, nil)
		unlock := lock(t, path)
		time.AfterFunc(locked, unlock)
		start := time.Now()
		if err := run(t, func() error { return Book(t.Context(), db, 1, "ada") }); err != nil {
			t.Fatalf("another connection was writing for %v, and Book gave up after %v: %v; want it to try until ctx ends", locked, time.Since(start), err)
		}
		checkTables(t, db, 0, 1)
	})
}

func TestCancelEndsTheRetries(t *testing.T) {
	path := newFile(t, 1)
	synctest.Test(t, func(t *testing.T) {
		db := open(t, path, nil)
		defer lock(t, path)()
		// An odd time, so that it falls inside a pause.
		const limit = 3*time.Second + 123457*time.Nanosecond
		ctx, cancel := context.WithTimeout(t.Context(), limit)
		defer cancel()
		start := time.Now()
		err := run(t, func() error { return Book(ctx, db, 1, "ada") })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Book returned %v after ctx ended, want an error wrapping context.DeadlineExceeded", err)
		}
		if took := time.Since(start); took != limit {
			t.Errorf("ctx ended after %v and Book returned after %v, want it to return at that moment", limit, took)
		}
		if n := db.Stats().InUse; n != 0 {
			t.Errorf("%d connection(s) still in use after Book returned", n)
		}
	})
}

var errStopped = errors.New("Book was still trying after 20000 statements")

var (
	writes = regexp.MustCompile(`(?i)\b(insert|update|delete|replace)\b`)
	insert = regexp.MustCompile(`(?i)\binsert\b`)
	update = regexp.MustCompile(`(?i)\bupdate\b`)
	commit = regexp.MustCompile(`(?i)\bcommit\b`)
)

// newFile creates a database with one show and returns its path. WAL lets
// connections read while another one writes.
func newFile(t *testing.T, seats int) string {
	t.Helper()
	if ownLock {
		t.Skip("see TestOneCustomer")
	}
	path := filepath.Join(t.TempDir(), "seats.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(t.Context(), `
		PRAGMA journal_mode = WAL;
		CREATE TABLE shows (
			id         INTEGER PRIMARY KEY,
			seats_left INTEGER NOT NULL
		);
		CREATE TABLE bookings (
			show_id  INTEGER NOT NULL REFERENCES shows (id),
			customer TEXT NOT NULL,
			UNIQUE (show_id, customer)
		);`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "INSERT INTO shows VALUES (1, ?)", seats); err != nil {
		t.Fatal(err)
	}
	return path
}

// open opens the database at path. before, if not nil, sees each statement
// first. If it returns an error, the statement fails with it and does not run.
func open(t *testing.T, path string, before func(stmt string) error) *sql.DB {
	t.Helper()
	return openWatched(t, path, before, nil)
}

// openWatched is open with a second function, called after each COMMIT that
// worked.
func openWatched(t *testing.T, path string, before func(stmt string) error, committed func()) *sql.DB {
	t.Helper()
	plain, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	plain.Close() // only its driver is needed
	db := sql.OpenDB(&connector{path: path, driver: plain.Driver(), before: before, committed: committed})
	t.Cleanup(func() { db.Close() })
	return db
}

// lock takes the write lock, as a slow writer elsewhere would, and returns a
// function that gives it back.
func lock(t *testing.T, path string) (unlock func()) {
	t.Helper()
	conn, err := open(t, path, nil).Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	return sync.OnceFunc(func() {
		conn.ExecContext(context.Background(), "ROLLBACK")
		conn.Close()
	})
}

// run calls book. If book never ends by itself, open stops it after 20000
// statements. That ends the test if there was no pause between them.
func run(t *testing.T, book func() error) error {
	t.Helper()
	start := time.Now()
	err := errStopped
	done := make(chan struct{})
	go func() {
		defer close(done)
		err = book()
	}()
	select {
	case <-done:
		if took := time.Since(start); err == errStopped && took == 0 {
			t.Fatal("Book sent 20000 statements without a pause")
		} else if err == errStopped {
			err = fmt.Errorf("%w (%v on the test's clock)", err, took.Round(time.Millisecond))
		}
		return err
	case <-time.After(100 * time.Hour):
		t.Fatal("Book was still trying after 100 hours on the test's clock")
		return nil
	}
}

func checkTables(t *testing.T, db *sql.DB, wantLeft, wantBookings int) {
	t.Helper()
	if n := db.Stats().InUse; n != 0 {
		t.Errorf("%d connection(s) still in use after Book returned", n)
	}
	left, bookings := counts(t, db)
	if left != wantLeft || bookings != wantBookings {
		t.Errorf("the database has %d booking(s) and %d seat(s) left, want %d and %d", bookings, left, wantBookings, wantLeft)
	}
}

func counts(t *testing.T, db *sql.DB) (left, bookings int) {
	t.Helper()
	err := db.QueryRowContext(t.Context(), "SELECT seats_left, (SELECT count(*) FROM bookings) FROM shows").Scan(&left, &bookings)
	if err != nil {
		t.Fatal(err)
	}
	return left, bookings
}

// connector opens connections whose statements the test can see.
type connector struct {
	path       string
	driver     driver.Driver
	before     func(stmt string) error
	committed  func()
	statements atomic.Int64
}

func (c *connector) Driver() driver.Driver { return c.driver }

func (c *connector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.driver.Open(c.path)
	if err != nil {
		return nil, err
	}
	return &watchedConn{conn.(sqliteConn), c}, nil
}

type sqliteConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
}

type watchedConn struct {
	sqliteConn
	c *connector
}

func (w *watchedConn) see(stmt string) error {
	if w.c.statements.Add(1)%20000 == 0 {
		runtime.Goexit() // see run
	}
	if w.c.before != nil {
		return w.c.before(stmt)
	}
	return nil
}

func (w *watchedConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := w.see("BEGIN"); err != nil {
		return nil, err
	}
	tx, err := w.sqliteConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &watchedTx{tx, w}, nil
}

type watchedTx struct {
	driver.Tx
	w *watchedConn
}

func (tx *watchedTx) Commit() error {
	err := tx.Tx.Commit()
	tx.w.saw("COMMIT", err)
	return err
}

func (w *watchedConn) saw(stmt string, err error) {
	if w.c.committed != nil && err == nil && commit.MatchString(stmt) {
		w.c.committed()
	}
}

func (w *watchedConn) PrepareContext(ctx context.Context, stmt string) (driver.Stmt, error) {
	if err := w.see(stmt); err != nil {
		return nil, err
	}
	return w.sqliteConn.PrepareContext(ctx, stmt)
}

func (w *watchedConn) ExecContext(ctx context.Context, stmt string, args []driver.NamedValue) (driver.Result, error) {
	if err := w.see(stmt); err != nil {
		return nil, err
	}
	res, err := w.sqliteConn.ExecContext(ctx, stmt, args)
	w.saw(stmt, err)
	return res, err
}

func (w *watchedConn) QueryContext(ctx context.Context, stmt string, args []driver.NamedValue) (driver.Rows, error) {
	if err := w.see(stmt); err != nil {
		return nil, err
	}
	return w.sqliteConn.QueryContext(ctx, stmt, args)
}
