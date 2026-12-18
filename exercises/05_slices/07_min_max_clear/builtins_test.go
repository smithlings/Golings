package builtins

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestClamp(t *testing.T) {
	cases := []struct{ v, want int }{{-5, 0}, {50, 50}, {250, 100}}
	for _, c := range cases {
		if got := Clamp(c.v, 0, 100); got != c.want {
			t.Errorf("Clamp(%d, 0, 100) = %d, want %d", c.v, got, c.want)
		}
	}
}

func TestReset(t *testing.T) {
	counters := []int{3, 1, 4}
	Reset(counters)
	if !slices.Equal(counters, []int{0, 0, 0}) {
		t.Errorf("after Reset counters = %v, want [0 0 0]: setting the parameter to nil does not reach the caller", counters)
	}
}

// TestClampUsesBuiltins reads builtins.go: the point of the exercise is to
// write Clamp with min and max, so a one-word fix to the old branches does
// not pass. If a correct version of yours is rejected, the check is at
// fault: compare it with solutions/ and move on.
func TestClampUsesBuiltins(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "builtins.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "Clamp" {
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok {
						used[id.Name] = true
					}
				}
				return true
			})
		}
	}
	if !used["min"] || !used["max"] {
		t.Errorf("Clamp does not call both min and max: this exercise is about the built-ins")
	}
}
