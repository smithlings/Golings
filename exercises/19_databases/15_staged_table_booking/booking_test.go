package tables

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"modernc.org/sqlite"
)

const friday, saturday = "2026-03-13", "2026-03-14"

func TestReserve(t *testing.T) {
	door, kitchen := twoComputers(t)
	first := door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor"})
	second := kitchen.reserve(Booking{Table: 3, Day: saturday, Guest: "Lind"})
	third := kitchen.reserve(Booking{Table: 1, Day: friday, Guest: "O'Neill"})
	if first == second || second == third || first == third {
		t.Errorf("three bookings got the ids %d, %d and %d, want three different ones", first, second, third)
	}
	for _, c := range []computer{door, kitchen} {
		c.shows(friday, seat{third, 1, "O'Neill"}, seat{first, 3, "Okafor"})
		c.shows(saturday, seat{second, 3, "Lind"})
		c.shows("2026-03-15")
	}
}

func TestTaken(t *testing.T) {
	door, kitchen := twoComputers(t)
	id := door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor"})
	for _, c := range []computer{door, kitchen} {
		for _, guest := range []string{"Lind", "Okafor"} {
			c.refuses(ErrTaken, Booking{Table: 3, Day: friday, Guest: guest})
		}
	}
	door.shows(friday, seat{id, 3, "Okafor"})
}

func TestNoSuchTable(t *testing.T) {
	door, _ := twoComputers(t)
	for _, table := range []int{-1, 0, 9} {
		door.refuses(ErrNoTable, Booking{Table: table, Day: friday, Guest: "Lind"})
	}
	door.shows(friday)
	door.reserve(Booking{Table: 1, Day: friday, Guest: "Lind"})
	door.reserve(Booking{Table: 8, Day: friday, Guest: "Lind"})
}

// While the door books, the kitchen books the same table just before one of the
// statements that the door sends to the database. Each statement has its turn.
func TestTheOtherComputerIsInBetween(t *testing.T) {
	inBetween(t, nil,
		func(door computer) error {
			_, err := door.Reserve(t.Context(), Booking{Table: 3, Day: friday, Guest: "door"})
			return err
		},
		Booking{Table: 3, Day: friday, Guest: "kitchen"})
}

func TestBothAtTheSameTime(t *testing.T) {
	door, kitchen := twoComputers(t)
	for table := 1; table <= 8; table++ {
		var wg sync.WaitGroup
		errs := make([]error, 6)
		for i := range errs {
			c := []computer{door, kitchen}[i%2]
			wg.Go(func() { _, errs[i] = c.Reserve(t.Context(), Booking{Table: table, Day: friday, Guest: "rush"}) })
		}
		wg.Wait()
		got := 0
		for _, err := range errs {
			if err == nil {
				got++
			} else if !errors.Is(err, ErrTaken) {
				t.Errorf("table %d was booked six times at the same moment, and one got %v, want the table or ErrTaken", table, err)
			}
		}
		if got != 1 {
			t.Fatalf("table %d was booked six times at the same moment, and %d were told that they have it, want 1", table, got)
		}
	}
}

// The database goes away just before one of the statements.
func TestNoDatabase(t *testing.T) {
	path := newFile(t)
	for n := 1; ; n++ {
		line := &line{path: path, stopAt: -1}
		door := open(t, line)
		line.start(n, nil)
		_, err := door.Reserve(t.Context(), Booking{Table: 3, Day: friday, Guest: "Okafor"})
		if line.seen < n {
			break // Reserve sends fewer statements than that
		}
		if err == nil || errors.Is(err, ErrTaken) || errors.Is(err, ErrNoTable) {
			t.Fatalf("the database went away, and Reserve returned %v, want the error of the database", err)
		}
	}
}

// One statement fails, and the database is there again for the next one.
func TestOneStatementFails(t *testing.T) {
	for _, taken := range []bool{false, true} {
		oneFails(t,
			func(door computer) {
				if taken {
					door.reserve(Booking{Table: 3, Day: friday, Guest: "Okafor"})
				}
			},
			func(door computer) error {
				_, err := door.Reserve(t.Context(), Booking{Table: 3, Day: friday, Guest: "Lind"})
				return err
			},
			func(door computer, failure, err error) {
				if errors.Is(err, ErrNoTable) || errors.Is(err, ErrTaken) && !taken || err == nil && taken {
					t.Errorf("a statement of Reserve failed with %q, the table was taken: %v, and Reserve returned %v, want the error of the database", failure, taken, err)
				}
				var want []string
				if taken {
					want = []string{"Okafor"}
				} else if err == nil {
					want = []string{"Lind"}
				}
				all, evening := door.Evening(t.Context(), friday)
				var got []string
				for _, b := range all {
					got = append(got, b.Guest)
				}
				if evening != nil || !slices.Equal(got, want) {
					t.Errorf("a statement of Reserve failed with %q, and Reserve returned %v: the evening shows the guests %q, %v, want %q", failure, err, got, evening, want)
				}
			})
	}
}

// oneFails calls before, act and after, in a new database each time: first the first statement
// of act fails, then the second, and so on. The errors are two that SQLite really returns.
func oneFails(t *testing.T, before func(door computer), act func(door computer) error, after func(door computer, failure, err error)) {
	t.Helper()
	path := newFile(t)
	db, other := open(t, &line{path: path, stopAt: -1, impatient: true}).db, open(t, &line{path: path, stopAt: -1}).db
	_, noTable := db.ExecContext(t.Context(), "INSERT INTO nowhere VALUES (1)")
	tx, err := other.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, locked := db.BeginTx(t.Context(), nil)
	tx.Rollback()
	for _, failure := range []error{noTable, locked} {
		if failure == nil {
			t.Fatal("SQLite should have returned an error")
		}
		for n := 1; n < 100 && !t.Failed(); n++ {
			l := &line{path: newFile(t), stopAt: -1}
			door := open(t, l)
			before(door)
			l.start(0, nil)
			l.failAt, l.failure = n, failure
			err := act(door)
			enough := l.failAt > 0 // act sent fewer statements than that
			l.failAt = 0
			after(door, failure, err)
			if enough {
				break
			}
		}
	}
}

// ownLock is set when a computer, alone with the database, waits for a lock. Only its own
// call can hold it, and the other tests would wait for it for five seconds, again and again.
var ownLock bool

// computer is one of the two, with a connection of its own.
type computer struct {
	*Book
	t  *testing.T
	db *sql.DB
}

func twoComputers(t *testing.T) (door, kitchen computer) {
	path := newFile(t)
	return open(t, &line{path: path, stopAt: -1}), open(t, &line{path: path, stopAt: -1})
}

func (c computer) reserve(r Booking) int64 {
	c.t.Helper()
	id, err := c.Reserve(c.t.Context(), r)
	c.alone("Reserve", err)
	if err != nil {
		c.t.Fatalf("Reserve(%+v): %v", r, err)
	}
	c.idle("Reserve")
	return id
}

func (c computer) refuses(want error, r Booking) {
	c.t.Helper()
	_, err := c.Reserve(c.t.Context(), r)
	c.alone("Reserve", err)
	if !errors.Is(err, want) {
		c.t.Fatalf("Reserve(%+v): error %v, want %q", r, err, want)
	}
	c.idle("Reserve")
}

// alone ends the test if what has waited for a lock, although nobody else was writing.
func (c computer) alone(what string, err error) {
	c.t.Helper()
	if err != nil && strings.Contains(err.Error(), "database is locked") {
		ownLock = true
		c.t.Fatalf("%s: %v. Nobody else is using the database, so it waits for itself. Does a statement go through b.db while the transaction is open? The other tests are left out until this one passes", what, err)
	}
}

// idle ends the test if a transaction is still open. Everybody else would wait for it.
func (c computer) idle(what string) {
	c.t.Helper()
	if n := c.db.Stats().InUse; n != 0 {
		c.t.Fatalf("%s has returned, and %d connection is still in use, maybe with an open transaction", what, n)
	}
}

type seat struct {
	id    int64
	table int
	guest string
}

func (c computer) shows(day string, want ...seat) {
	c.t.Helper()
	all, err := c.Evening(c.t.Context(), day)
	if err != nil {
		c.t.Fatalf("Evening(%s): %v", day, err)
	}
	var got []seat
	for _, b := range all {
		got = append(got, seat{b.ID, b.Table, b.Guest})
	}
	if !slices.Equal(got, want) {
		c.t.Errorf("Evening(%s) shows (id, table, guest)\n%v, want\n%v", day, got, want)
	}
}

// inBetween lets act run on the computer at the door, after before. The kitchen books r
// just before the first statement of act, then in a new database before the second, and so
// on. Only one of the two may get what it wants.
func inBetween(t *testing.T, before func(door computer), act func(door computer) error, r Booking) {
	t.Helper()
	for n := 1; n < 100; n++ {
		l := &line{path: newFile(t), stopAt: -1}
		door := open(t, l)
		if before != nil {
			before(door)
		}
		kitchen := open(t, &line{path: l.path, stopAt: -1, impatient: true})
		var inKitchen error
		l.start(-1, func(seen int) {
			if seen == n {
				_, inKitchen = kitchen.Reserve(t.Context(), r)
			}
		})
		atTheDoor := act(door)
		if l.seen < n {
			return
		}
		if atTheDoor == nil && inKitchen == nil {
			t.Fatalf("both computers wanted table %d, and both were told that they have it", r.Table)
		}
		if atTheDoor != nil && inKitchen != nil {
			t.Fatalf("both computers wanted table %d, and nobody got it: %v, and %v", r.Table, atTheDoor, inKitchen)
		}
		if atTheDoor != nil && !errors.Is(atTheDoor, ErrTaken) {
			t.Fatalf("the kitchen was faster, and the door got %v, want ErrTaken", atTheDoor)
		}
	}
}

func newFile(t *testing.T) string {
	t.Helper()
	if ownLock {
		t.Skip("a call waits for itself, see the first failure")
	}
	path := filepath.Join(t.TempDir(), "tables.db")
	db, err := sql.Open("sqlite", path+"?_pragma=synchronous(0)") // does not wait for the disk
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(t.Context(), "PRAGMA journal_mode = WAL"); err != nil {
		t.Fatal(err)
	}
	return path
}

func open(t *testing.T, l *line) computer {
	t.Helper()
	db := sql.OpenDB(l)
	t.Cleanup(func() { db.Close() })
	book, err := New(t.Context(), db)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return computer{book, t, db}
}

// line is the line to the database. The test can listen and can cut it.
type line struct {
	path      string
	impatient bool // does not wait for another writer

	seen   int
	stopAt int // the line is cut before this statement
	listen func(seen int)

	failAt  int // this statement does not run, it returns failure, and the next one runs again
	failure error
}

var errCut = errors.New("no connection to the database")

// start counts from here on.
func (l *line) start(stopAt int, listen func(seen int)) {
	l.seen, l.stopAt, l.listen = 0, stopAt, listen
}

func (l *line) next() error {
	if l.stopAt < 0 && l.listen == nil {
		return nil // here several goroutines may use the line
	}
	l.seen++
	if l.stopAt > 0 && l.seen >= l.stopAt {
		return errCut
	}
	if l.failAt > 0 && l.seen == l.failAt {
		l.failAt = 0
		return l.failure
	}
	if l.listen != nil {
		l.listen(l.seen)
	}
	return nil
}

func (l *line) Driver() driver.Driver { return &sqlite.Driver{} }

func (l *line) Connect(context.Context) (driver.Conn, error) {
	wait := "5000"
	if l.impatient {
		wait = "1"
	}
	conn, err := l.Driver().Open(l.path + "?_txlock=immediate&_pragma=synchronous(0)&_pragma=busy_timeout(" + wait + ")")
	if err != nil {
		return nil, err
	}
	return &wire{conn.(sqliteConn), l}, nil
}

type sqliteConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
}

type wire struct {
	sqliteConn
	l *line
}

func (w *wire) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := w.l.next(); err != nil {
		return nil, err
	}
	tx, err := w.sqliteConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &wireTx{tx, w.l}, nil
}

type wireTx struct {
	driver.Tx
	l *line
}

func (tx *wireTx) Commit() error {
	if err := tx.l.next(); err != nil {
		return errors.Join(err, tx.Tx.Rollback()) // SQLite does this when a computer is gone
	}
	return tx.Tx.Commit()
}

func (w *wire) PrepareContext(ctx context.Context, stmt string) (driver.Stmt, error) {
	if err := w.l.next(); err != nil {
		return nil, err
	}
	return w.sqliteConn.PrepareContext(ctx, stmt)
}

func (w *wire) ExecContext(ctx context.Context, stmt string, args []driver.NamedValue) (driver.Result, error) {
	if err := w.l.next(); err != nil {
		return nil, err
	}
	return w.sqliteConn.ExecContext(ctx, stmt, args)
}

func (w *wire) QueryContext(ctx context.Context, stmt string, args []driver.NamedValue) (driver.Rows, error) {
	if err := w.l.next(); err != nil {
		return nil, err
	}
	return w.sqliteConn.QueryContext(ctx, stmt, args)
}
