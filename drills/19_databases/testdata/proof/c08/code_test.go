package c08

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

// shelf is a database with one number. It carries out every statement, and
// the first answers get lost.
type shelf struct{ bags, statements, lost int }

func (s *shelf) Connect(context.Context) (driver.Conn, error) { return conn{s}, nil }
func (s *shelf) Driver() driver.Driver                        { return nil }

type conn struct{ *shelf }

func (conn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (conn) Close() error                        { return nil }
func (conn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c conn) ExecContext(_ context.Context, _ string, args []driver.NamedValue) (driver.Result, error) {
	c.bags = int(args[0].Value.(int64))
	c.statements++
	if c.statements <= c.lost {
		return nil, errors.New("connection lost")
	}
	return driver.RowsAffected(1), nil
}

func TestALostAnswer(t *testing.T) {
	for _, tt := range []struct {
		lost, statements int
		fails            bool
	}{{0, 1, false}, {2, 3, false}, {3, 3, true}} {
		db := &shelf{bags: 55, lost: tt.lost}
		s := &Store{sql.OpenDB(db)}
		err := s.SetBags(t.Context(), 1, 40)
		if db.bags != 40 || db.statements != tt.statements || (err != nil) != tt.fails {
			t.Errorf("%d answers lost: %d bags after %d statements, error %v", tt.lost, db.bags, db.statements, err)
		}
	}
}
