package migrations

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"modernc.org/sqlite"
)

// The steps of the program so far. Step 3 does not fail if it runs twice, it only makes the
// plots too expensive.
var clubSteps = []Step{
	{1, `CREATE TABLE plots (no INTEGER PRIMARY KEY, sqm INTEGER NOT NULL);
		INSERT INTO plots VALUES (1, 200), (2, 250), (3, 180);`},
	{2, `ALTER TABLE plots ADD COLUMN cents INTEGER NOT NULL DEFAULT 0;
		UPDATE plots SET cents = sqm * 25;`},
	{3, `UPDATE plots SET cents = cents + 1000`},
	{4, `CREATE TABLE diary (note TEXT NOT NULL);
		CREATE TRIGGER new_price AFTER UPDATE OF cents ON plots BEGIN
			INSERT INTO diary VALUES ('plot ' || NEW.no || ' cost ' || OLD.cents);
			INSERT INTO diary VALUES ('now ' || NEW.cents || '; tell the gardener');
		END;`},
	{5, `UPDATE plots SET cents = cents - 500 WHERE no = 2`},
}

func TestFirstStart(t *testing.T) {
	file := newClubFile(t)
	clubStarts(t, file, clubSteps)
	wantClubSteps(t, file, "after the first start", 5)
}

func TestStartAgain(t *testing.T) {
	file := newClubFile(t)
	for _, start := range []string{"first", "second", "third"} {
		clubStarts(t, file, clubSteps)
		wantClubSteps(t, file, "after the "+start+" start", 5)
	}
}

func TestNewVersions(t *testing.T) {
	for _, versions := range [][]int{{1, 2, 3, 4, 5}, {0, 2, 5}, {3, 3, 4}} {
		file := newClubFile(t)
		for _, n := range versions {
			clubStarts(t, file, clubSteps[:n])
			wantClubSteps(t, file, fmt.Sprintf("the versions of the program had %v steps. After the one with %d", versions, n), n)
		}
	}
}

func TestStepFails(t *testing.T) {
	file := newClubFile(t)
	broken := slices.Clone(clubSteps)
	broken[2].SQL = "INSERT INTO sheds VALUES ('blue')"
	for range 2 {
		db := openClub(t, &clubLine{file: file})
		err := Migrate(t.Context(), db, broken)
		noOwnLock(t, err)
		if _, ok := errors.AsType[*sqlite.Error](err); !ok {
			t.Fatalf("step 3 of 5 fails, and Migrate returned %v, want an error that wraps the one of the database", err)
		}
		if !strings.Contains(err.Error(), "3") || !strings.Contains(err.Error(), "sheds") {
			t.Errorf("step 3 of 5 fails because there is no table sheds, and Migrate returned %q, want an error with the number of the step and the reason", err)
		}
		if n := db.Stats().InUse; n != 0 {
			t.Fatalf("step 3 of 5 failed, Migrate has returned, and %d connection is still in use, maybe with an open transaction", n)
		}
		db.Close()
		wantClubSteps(t, file, "step 3 of 5 failed. After that", 2)
	}
	clubStarts(t, file, clubSteps)
	wantClubSteps(t, file, "step 3 failed, and the next version has a better one. After its start", 5)
}

// The database goes away just before one of the statements of Migrate, and does not come back.
// Each statement has its turn.
func TestDatabaseGoesAway(t *testing.T) {
	for n := 1; ; n++ {
		line := &clubLine{file: newClubFile(t), at: n, gone: true}
		err := Migrate(t.Context(), openClub(t, line), clubSteps)
		if line.seen < n {
			return // Migrate sends fewer statements than that
		}
		if err == nil {
			t.Fatalf("the database went away just before statement %d of Migrate, and Migrate returned nil, want the error", n)
		}
	}
}

// clubStarts does what the program does when it starts, with a connection of its own.
func clubStarts(t *testing.T, file string, steps []Step) {
	t.Helper()
	db := openClub(t, &clubLine{file: file})
	err := Migrate(t.Context(), db, steps)
	noOwnLock(t, err)
	if err != nil {
		t.Fatalf("Migrate with %d steps: %v", len(steps), err)
	}
	if n := db.Stats().InUse; n != 0 {
		t.Fatalf("Migrate has returned, and %d connection is still in use, maybe with an open transaction", n)
	}
	db.Close()
}

// clubWaits is set when Migrate, alone with the database, waits for a lock. Only Migrate can
// hold it, and the other tests would wait for five seconds, again and again.
var clubWaits bool

func noOwnLock(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "database is locked") {
		clubWaits = true
		t.Fatalf("Migrate: %v. Nobody else is using the database, so Migrate waits for itself. Does a statement go through db while a transaction is open? The other tests are left out until this one passes", err)
	}
}

// wantClubSteps checks that the database is as the first n steps make it.
func wantClubSteps(t *testing.T, file, when string, n int) {
	t.Helper()
	db := openClub(t, &clubLine{file: file})
	defer db.Close()
	if got, want := readClub(t, db), clubAfter(t, n); got != want {
		t.Fatalf("%s, the database has\n%swant what steps 1 to %d make of it:\n%s", when, got, n, want)
	}
}

var clubStates = map[int]string{}

// clubAfter returns what readClub finds after the first n steps, each run once.
func clubAfter(t *testing.T, n int) string {
	t.Helper()
	if state, ok := clubStates[n]; ok {
		return state
	}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, s := range clubSteps[:n] {
		if _, err := db.ExecContext(t.Context(), s.SQL); err != nil {
			t.Fatal(err)
		}
	}
	clubStates[n] = readClub(t, db)
	return clubStates[n]
}

// readClub describes the tables of the club. It says nothing about others, because Migrate may
// have some of its own.
func readClub(t *testing.T, db *sql.DB) string {
	t.Helper()
	var out strings.Builder
	for _, table := range []string{"plots", "diary"} {
		var known bool
		err := db.QueryRowContext(t.Context(), "SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE name = ?)", table).Scan(&known)
		if err != nil {
			t.Fatal(err)
		}
		if !known {
			fmt.Fprintf(&out, "  no table %s\n", table)
			continue
		}
		rows, err := db.QueryContext(t.Context(), "SELECT * FROM "+table+" ORDER BY rowid")
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, "  table %s (%s):", table, strings.Join(columns, ", "))
		for rows.Next() {
			row := make([]any, len(columns))
			into := make([]any, len(columns))
			for i := range row {
				into[i] = &row[i]
			}
			if err := rows.Scan(into...); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, " %v", row)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
		out.WriteString("\n")
	}
	var triggers int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM sqlite_schema WHERE name = 'new_price'").Scan(&triggers); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(&out, "  triggers: %d\n", triggers)
	return out.String()
}

func newClubFile(t *testing.T) string {
	t.Helper()
	if clubWaits {
		t.Skip("Migrate waits for itself, see the first failure")
	}
	file := filepath.Join(t.TempDir(), "club.db")
	db, err := sql.Open("sqlite", file+"?_pragma=synchronous(0)") // does not wait for the disk
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(t.Context(), "PRAGMA journal_mode = WAL"); err != nil {
		t.Fatal(err)
	}
	return file
}

func openClub(t *testing.T, line *clubLine) *sql.DB {
	db := sql.OpenDB(line)
	t.Cleanup(func() { db.Close() })
	return db
}

// clubLine is the line to the database. The test sees each statement on it and can cut it.
type clubLine struct {
	file string
	seen int
	at   int                    // something happens just before this statement:
	gone bool                   // the database goes away and does not come back
	fail error                  // or this one statement fails
	call func(statement string) // or the test does something, and then the statement runs
}

var errClubGone = errors.New("no connection to the database")

func (l *clubLine) next(statement string) error {
	if l.at == 0 {
		return nil
	}
	l.seen++
	switch {
	case l.gone && l.seen >= l.at:
		return errClubGone
	case l.fail != nil && l.seen == l.at:
		return l.fail
	case l.call != nil && l.seen == l.at:
		l.call(statement)
	}
	return nil
}

func (l *clubLine) Driver() driver.Driver {
	db, err := sql.Open("sqlite", l.file)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	return db.Driver()
}

func (l *clubLine) Connect(context.Context) (driver.Conn, error) {
	conn, err := l.Driver().Open(l.file + "?_txlock=immediate&_pragma=synchronous(0)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	return &clubConn{conn.(clubDriverConn), l}, nil
}

type clubDriverConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
}

type clubConn struct {
	clubDriverConn
	line *clubLine
}

func (c *clubConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := c.line.next("BEGIN"); err != nil {
		return nil, err
	}
	tx, err := c.clubDriverConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &clubTx{tx, c.line}, nil
}

type clubTx struct {
	driver.Tx
	line *clubLine
}

func (tx *clubTx) Commit() error {
	if err := tx.line.next("COMMIT"); err != nil {
		return errors.Join(err, tx.Tx.Rollback()) // SQLite does this when a program is gone
	}
	return tx.Tx.Commit()
}

func (c *clubConn) PrepareContext(ctx context.Context, statement string) (driver.Stmt, error) {
	if err := c.line.next(statement); err != nil {
		return nil, err
	}
	return c.clubDriverConn.PrepareContext(ctx, statement)
}

func (c *clubConn) ExecContext(ctx context.Context, statement string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.line.next(statement); err != nil {
		return nil, err
	}
	return c.clubDriverConn.ExecContext(ctx, statement, args)
}

func (c *clubConn) QueryContext(ctx context.Context, statement string, args []driver.NamedValue) (driver.Rows, error) {
	if err := c.line.next(statement); err != nil {
		return nil, err
	}
	return c.clubDriverConn.QueryContext(ctx, statement, args)
}
