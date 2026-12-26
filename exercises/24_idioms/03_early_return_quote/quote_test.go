package quote

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// wantErr says in words which error a test wants.
func wantErr(err error) string {
	if err == nil {
		return "no error"
	}
	return fmt.Sprintf("an error that wraps %q", err)
}

func TestQuote(t *testing.T) {
	tests := []struct {
		order   Order
		want    int
		wantErr error
	}{
		{Order{"DE", 1, false, false}, 599, nil},
		{Order{"DE", 1000, false, false}, 599, nil},
		{Order{"DE", 1001, false, false}, 699, nil},
		{Order{"FR", 2500, true, false}, 2298, nil},
		{Order{"DE", 30000, false, false}, 3499, nil},
		{Order{"DE", 30001, false, false}, 0, ErrTooHeavy},
		{Order{"US", 500, false, false}, 0, ErrNoRoute},
		{Order{"", 500, false, false}, 0, ErrNoCountry},
		{Order{"DE", 0, false, false}, 0, ErrBadWeight},
		{Order{"FR", -200, true, false}, 0, ErrBadWeight},
	}
	for _, tc := range tests {
		got, err := Quote(tc.order)
		if !errors.Is(err, tc.wantErr) {
			t.Errorf("Quote(%+v) error = %v, want %s", tc.order, err, wantErr(tc.wantErr))
			continue
		}
		if got != tc.want {
			t.Errorf("Quote(%+v) = %d, want %d", tc.order, got, tc.want)
		}
	}
}

func TestTotal(t *testing.T) {
	good, cancelled := Order{Country: "DE", WeightGrams: 1000}, Order{Cancelled: true}
	noRoute, tooHeavy := Order{Country: "US", WeightGrams: 500}, Order{Country: "DE", WeightGrams: 40000}
	for _, tc := range []struct {
		name    string
		orders  []Order
		want    int
		wantErr error
		names   string // the order that the error must name
	}{
		{"no orders", nil, 0, nil, ""},
		{"two orders", []Order{good, good}, 1198, nil, ""},
		{"a cancelled order costs nothing and is not checked", []Order{cancelled, good}, 599, nil, ""},
		{"a bad order", []Order{good, noRoute, good}, 0, ErrNoRoute, "order 2"},
		{"a cancelled order counts in the number", []Order{cancelled, good, noRoute}, 0, ErrNoRoute, "order 3"},
		{"two bad orders", []Order{good, tooHeavy, noRoute}, 0, ErrTooHeavy, "order 2"},
	} {
		got, err := Total(tc.orders)
		if got != tc.want || !errors.Is(err, tc.wantErr) {
			t.Errorf("%s: Total = %d, %v, want %d and %s", tc.name, got, err, tc.want, wantErr(tc.wantErr))
		} else if err != nil && !strings.Contains(err.Error(), tc.names) {
			t.Errorf("%s: Total error = %q, want it to name %q", tc.name, err, tc.names)
		}
	}
}

// leaves reports whether a block ends by leaving it.
func leaves(b *ast.BlockStmt) bool {
	if len(b.List) == 0 {
		return false
	}
	switch s := b.List[len(b.List)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return s.Tok == token.CONTINUE
	}
	return false
}

// TestIdioms reads quote.go and reports how deep the if statements nest.
// An else if continues the same level; only an if inside a block counts.
func TestIdioms(t *testing.T) {
	const maxDepth = 2
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "quote.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		deepest, line := 0, 0
		var walk func(n ast.Node, depth int)
		var visitIf func(ifs *ast.IfStmt, depth int)
		visitIf = func(ifs *ast.IfStmt, depth int) {
			d := depth + 1
			if d > deepest {
				deepest, line = d, fset.Position(ifs.Pos()).Line
			}
			walk(ifs.Body, d)
			switch e := ifs.Else.(type) {
			case *ast.IfStmt:
				visitIf(e, depth)
			case *ast.BlockStmt:
				if leaves(ifs.Body) {
					t.Errorf("%s, line %d: the if above this else already left, so the else is not needed. Without it, the code moves one step to the left", fn.Name.Name, fset.Position(e.Pos()).Line)
				}
				walk(e, d)
			}
		}
		walk = func(n ast.Node, depth int) {
			ast.Inspect(n, func(c ast.Node) bool {
				if ifs, ok := c.(*ast.IfStmt); ok {
					visitIf(ifs, depth)
					return false
				}
				return true
			})
		}
		walk(fn.Body, 0)
		if deepest > maxDepth {
			t.Errorf("%s nests if statements %d deep (line %d). The return for each failed check ends up far below the check, and a branch that returns nothing is easy to miss",
				fn.Name.Name, deepest, line)
		}
	}
}
