package playlist

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestHas(t *testing.T) {
	list := []string{"Intro", "Blue", "Outro"}
	if !Has(list, "Blue") || Has(list, "Red") {
		t.Errorf("Has: want true for Blue, false for Red")
	}
}

func TestAddAfter(t *testing.T) {
	got := AddAfter([]string{"Intro", "Blue", "Outro"}, "Blue", "Green")
	if want := []string{"Intro", "Blue", "Green", "Outro"}; !slices.Equal(got, want) {
		t.Errorf("AddAfter = %v, want %v", got, want)
	}
	got = AddAfter([]string{"Intro"}, "Missing", "Green")
	if want := []string{"Intro", "Green"}; !slices.Equal(got, want) {
		t.Errorf("AddAfter with missing anchor = %v, want %v", got, want)
	}
}

func TestRemove(t *testing.T) {
	got := Remove([]string{"Intro", "Blue", "Outro", "Blue"}, "Blue")
	if want := []string{"Intro", "Outro", "Blue"}; !slices.Equal(got, want) {
		t.Errorf("Remove = %v, want %v (only the first match goes)", got, want)
	}
	got = Remove([]string{"Intro"}, "Blue")
	if want := []string{"Intro"}; !slices.Equal(got, want) {
		t.Errorf("Remove of a missing song = %v, want %v", got, want)
	}
}

// A note on the check below. It reads your source code to look for one way
// of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and the check still rejects it, the check is at fault, not you. This kind
// of judgement is hard to grade by machine, and we are sorry for the
// trouble. To move on, comment out your version, copy ours from solutions/
// at the same path, and compare the two. Seeing what we were going for, and
// where you disagree with it, is part of the lesson.

// TestUsesSlicesNoLoops reads playlist.go and reports any loop in Has,
// AddAfter or Remove, and any of them that never calls a function from the
// slices package.
func TestUsesSlicesNoLoops(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "playlist.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !slices.Contains([]string{"Has", "AddAfter", "Remove"}, fn.Name.Name) {
			continue
		}
		usesSlices := false
		ast.Inspect(fn, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				t.Errorf("line %d: %s contains a loop. Its behaviour may be fine, but this exercise teaches the slices package, so the check wants no loop here",
					fset.Position(n.Pos()).Line, fn.Name.Name)
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Name == "slices" {
					usesSlices = true
				}
			}
			return true
		})
		if !usesSlices {
			t.Errorf("%s never calls a function from the slices package. Its behaviour may be fine, but this exercise teaches that package", fn.Name.Name)
		}
	}
}
