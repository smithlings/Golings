package c09

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"sync"
	"testing"
)

// shelf is a database with one number. read is called after each SELECT, before
// its row goes back.
type shelf struct {
	mu   sync.Mutex
	bags int64
	read func()
}

func (s *shelf) Connect(context.Context) (driver.Conn, error) { return conn{s}, nil }
func (s *shelf) Driver() driver.Driver                        { return nil }

type conn struct{ *shelf }

func (conn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (conn) Close() error                        { return nil }
func (conn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c conn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	c.mu.Lock()
	r := &row{bags: c.bags}
	c.mu.Unlock()
	c.read()
	return r, nil
}

func (c conn) ExecContext(_ context.Context, _ string, args []driver.NamedValue) (driver.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bags = args[0].Value.(int64)
	return driver.RowsAffected(1), nil
}

type row struct {
	bags int64
	done bool
}

func (*row) Columns() []string { return []string{"bags"} }
func (*row) Close() error      { return nil }
func (r *row) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done, dest[0] = true, r.bags
	return nil
}

func TestOneAfterTheOther(t *testing.T) {
	db := &shelf{bags: 10, read: func() {}}
	s := &Store{sql.OpenDB(db)}
	for _, bags := range []int{5, 3} {
		if err := s.Sell(t.Context(), 1, bags); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Sell(t.Context(), 1, 3); err != ErrTooFew || db.bags != 2 {
		t.Errorf("%d bags left, error %v", db.bags, err)
	}
}

func TestTwoTills(t *testing.T) {
	var both sync.WaitGroup
	both.Add(2)
	db := &shelf{bags: 10, read: func() { both.Done(); both.Wait() }}
	s := &Store{sql.OpenDB(db)}
	var tills sync.WaitGroup
	for _, bags := range []int{5, 3} {
		tills.Go(func() {
			if err := s.Sell(t.Context(), 1, bags); err != nil {
				t.Error(err)
			}
		})
	}
	tills.Wait()
	if db.bags != 5 && db.bags != 7 {
		t.Errorf("%d bags left, want a lost sale: 5 or 7", db.bags)
	}
}
