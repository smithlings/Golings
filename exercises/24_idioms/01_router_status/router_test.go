package routerstatus

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestStatus(t *testing.T) {
	tests := []struct {
		method, path string
		want         int
	}{
		{"GET", "/health", 200},
		{"HEAD", "/health", 200},
		{"GET", "/users/1", 200},
		{"POST", "/users/100", 200},
		{"GET", "/users/0", 404},
		{"GET", "/users/101", 404},
		{"GET", "/users/abc", 404},
		{"GET", "/users/", 404},
		{"GET", "/users/7/orders", 404},
		{"GET", "/admin/7", 404},
		{"GET", "5", 404},
		{"GET", "42", 404},
		{"DELETE", "/health", 405},
		{"get", "/health", 405},
	}
	for _, tc := range tests {
		if got := Status(tc.method, tc.path); got != tc.want {
			t.Errorf("Status(%q, %q) = %d, want %d", tc.method, tc.path, got, tc.want)
		}
	}
}

// TestIdioms reads router.go and reports the habits the header names.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "router.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if len(n.Rhs) != 1 {
				return true
			}
			call, ok := n.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			for i, lhs := range n.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Name == "_" {
					t.Errorf("line %d: result %d of %s is thrown away with _. Without it, the code after this line cannot tell a good value from a fallback. go doc %s says what it returns when it fails",
						fset.Position(n.Pos()).Line, i+1, callName(call), callName(call))
				}
			}
		case *ast.FuncDecl:
			comparisons := 0
			ast.Inspect(n, func(n ast.Node) bool {
				if b, ok := n.(*ast.BinaryExpr); ok && b.Op == token.NEQ && (isIdent(b.X, "method") || isIdent(b.Y, "method")) {
					comparisons++
				}
				return true
			})
			if comparisons > 1 {
				t.Errorf("%s compares method with != %d times. Each allowed method adds another clause to the chain, and one wrong && or != in it is easy to miss. A switch case can list several values",
					n.Name.Name, comparisons)
			}
		}
		return true
	})
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

func callName(call *ast.CallExpr) string {
	switch f := call.Fun.(type) {
	case *ast.SelectorExpr:
		if pkg, ok := f.X.(*ast.Ident); ok {
			return fmt.Sprintf("%s.%s", pkg.Name, f.Sel.Name)
		}
		return f.Sel.Name
	case *ast.Ident:
		return f.Name
	}
	return "the call"
}
