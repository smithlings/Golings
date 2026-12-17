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
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestQuote(t *testing.T) {
	tests := []struct {
		order   Order
		want    int
		wantErr error
	}{
		{Order{"DE", 1, false}, 599, nil},
		{Order{"DE", 1000, false}, 599, nil},
		{Order{"DE", 1001, false}, 699, nil},
		{Order{"FR", 2500, true}, 2298, nil},
		{Order{"DE", 30000, false}, 3499, nil},
		{Order{"DE", 30001, false}, 0, ErrTooHeavy},
		{Order{"US", 500, false}, 0, ErrNoRoute},
		{Order{"", 500, false}, 0, ErrNoCountry},
		{Order{"DE", 0, false}, 0, ErrBadWeight},
		{Order{"FR", -200, true}, 0, ErrBadWeight},
	}
	for _, tc := range tests {
		got, err := Quote(tc.order)
		if !errors.Is(err, tc.wantErr) {
			t.Errorf("Quote(%+v) error = %v, want %v", tc.order, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("Quote(%+v) = %d, want %d", tc.order, got, tc.want)
		}
	}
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
