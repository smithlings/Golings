package tags

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		in   []string
		want []string
	}{
		{nil, nil},
		{[]string{"go"}, []string{"go"}},
		{[]string{"web", "api"}, []string{"api", "web"}},
		{[]string{" Go ", "", "  "}, []string{"go"}},
		{[]string{"db", "api", "web", "api"}, []string{"api", "db", "web"}},
		{[]string{"go", "Go"}, []string{"go"}},
		{[]string{"go", "web", "GO", "WEB"}, []string{"go", "web"}},
	}
	for _, tc := range tests {
		got := Normalize(tc.in)
		if !slices.Equal(got, tc.want) {
			t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestIdioms reads tags.go and reports loops that count an index by hand and
// sorts that swap elements by hand.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "tags.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if loop, ok := n.(*ast.ForStmt); ok && plainIndexLoop(loop) {
			t.Errorf("line %d: this loop counts 0 to len one step at a time by hand, so its start, bound and step are each a place for an off-by-one",
				fset.Position(loop.Pos()).Line)
		}
		if a, ok := n.(*ast.AssignStmt); ok && swapsElements(a) {
			t.Errorf("line %d: swapping elements here means sorting by hand, and the slices package has a sort", fset.Position(a.Pos()).Line)
		}
		return true
	})
}

// plainIndexLoop reports whether loop is the shape range replaces:
// for i := 0; i < len(x) (or len(x)-k); i++. Loops that step by more than
// one, count down or start elsewhere have a reason to manage their index.
func plainIndexLoop(loop *ast.ForStmt) bool {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Rhs) != 1 {
		return false
	}
	if lit, ok := init.Rhs[0].(*ast.BasicLit); !ok || lit.Value != "0" {
		return false
	}
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || (cond.Op != token.LSS && cond.Op != token.LEQ) {
		return false
	}
	bound := cond.Y
	if b, ok := bound.(*ast.BinaryExpr); ok && b.Op == token.SUB {
		bound = b.X
	}
	call, ok := bound.(*ast.CallExpr)
	if !ok {
		return false
	}
	if fn, ok := call.Fun.(*ast.Ident); !ok || fn.Name != "len" {
		return false
	}
	post, ok := loop.Post.(*ast.IncDecStmt)
	return ok && post.Tok == token.INC
}

// swapsElements reports whether a has the shape x[i], x[j] = x[j], x[i].
func swapsElements(a *ast.AssignStmt) bool {
	if len(a.Lhs) != 2 || len(a.Rhs) != 2 {
		return false
	}
	for _, e := range []ast.Expr{a.Lhs[0], a.Lhs[1], a.Rhs[0], a.Rhs[1]} {
		if _, ok := e.(*ast.IndexExpr); !ok {
			return false
		}
	}
	return true
}
