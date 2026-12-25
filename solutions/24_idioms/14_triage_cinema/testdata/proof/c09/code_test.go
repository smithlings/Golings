package c09

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

type drive struct {
	write, close error
	closed       int
}

func (d *drive) Write(p []byte) (int, error) {
	if d.write != nil {
		return 0, d.write
	}
	return len(p), nil
}

func (d *drive) Close() error {
	d.closed++
	return d.close
}

func TestEveryErrorArrives(t *testing.T) {
	full, gone := errors.New("disk is full"), errors.New("no connection")
	for _, c := range []drive{{}, {close: full}, {write: gone}, {write: gone, close: full}} {
		d := &c
		var want error = c.close
		if c.write != nil {
			want = c.write
		}
		if err := WriteBookings(d, []string{"Ana C12"}); err != want || d.closed != 1 {
			t.Errorf("write %v, close %v: %v, want the error of Close", c.write, c.close, err)
		}
	}
}

func TestANamedResultReplacesTheVariable(t *testing.T) {
	compile := func(body string) error {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "a.go", "package a\nfunc f() (err error) {\n"+body+"\n}", 0)
		if err != nil {
			return err
		}
		_, err = new(types.Config).Check("a", fset, []*ast.File{file}, nil)
		return err
	}
	if err := compile("return err"); err != nil {
		t.Error(err)
	}
	if err := compile("var err error\nreturn err"); err == nil || !strings.Contains(err.Error(), "redeclared") {
		t.Errorf("both: %v, want err redeclared", err)
	}
}
