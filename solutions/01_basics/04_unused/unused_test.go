package unused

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
	"testing"
)

func TestFirstWord(t *testing.T) {
	cases := map[string]string{
		"go build ./...": "go",
		"vet":            "vet",
		"":               "",
	}
	for in, want := range cases {
		if got := FirstWord(in); got != want {
			t.Errorf("FirstWord(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestNothingPretended reads unused.go and reports statements that only quiet
// the compiler, such as _ = x.
func TestNothingPretended(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "unused.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	report := func(n ast.Node, what string) {
		t.Errorf("line %d: %s only quiets the compiler. Remove what is not used instead", fset.Position(n.Pos()).Line, what)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			if n.Name != nil && n.Name.Name == "_" {
				report(n, "import _")
			}
		case *ast.ValueSpec:
			for _, name := range n.Names {
				if name.Name != "_" {
					return true
				}
			}
			report(n, "a declaration of nothing but _")
		case *ast.AssignStmt:
			for _, left := range n.Lhs {
				if id, ok := left.(*ast.Ident); !ok || id.Name != "_" {
					return true
				}
			}
			report(n, "an assignment to nothing but _")
		}
		return true
	})
}
