package article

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
	"time"
)

var (
	first = time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)
	later = first.Add(time.Hour)
)

// checkTimes compares the times that somebody reads from the outer type with the
// ones inside its Timestamps.
func checkTimes(t *testing.T, name string, created, updated time.Time, inner Timestamps) {
	t.Helper()
	if !created.Equal(first) {
		t.Errorf("%s: Created = %v after two calls of Touch, want the time of the first, %v", name, created, first)
	}
	if !updated.Equal(later) {
		t.Errorf("%s: Updated = %v after two calls of Touch, want the time of the second, %v", name, updated, later)
	}
	if !inner.Created.Equal(created) || !inner.Updated.Equal(updated) {
		t.Errorf("%s: its Timestamps hold %v and %v, and its own fields say something else: there are two copies of the times", name, inner.Created, inner.Updated)
	}
}

// checkTouch reads article.go before a test calls Touch. A Touch that calls itself
// never ends, and Go then stops the whole test run with pages of output.
func checkTouch(t *testing.T, typeName string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "article.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "Touch" || fn.Recv == nil || len(fn.Recv.List[0].Names) == 0 {
			continue
		}
		recvType := fn.Recv.List[0].Type
		if star, ok := recvType.(*ast.StarExpr); ok {
			recvType = star.X
		}
		if id, ok := recvType.(*ast.Ident); !ok || id.Name != typeName {
			continue
		}
		recv := fn.Recv.List[0].Names[0].Name
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Touch" {
					if x, ok := sel.X.(*ast.Ident); ok && x.Name == recv {
						t.Fatalf("Touch of %s calls itself: inside it, %s.Touch is this same method again, and it would never end. Say that you mean the Touch of the embedded type", typeName, recv)
					}
				}
			case *ast.AssignStmt:
				for _, left := range n.Lhs {
					if sel, ok := left.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Created" || sel.Sel.Name == "Updated") {
						t.Errorf("Touch of %s sets %s itself. That is one more copy of the rule in the Touch of Timestamps, and a copy is where the bug came from", typeName, sel.Sel.Name)
					}
				}
			}
			return true
		})
	}
}

func TestArticle(t *testing.T) {
	checkTouch(t, "Article")
	a := Article{Title: "Release notes"}
	a.Touch(first)
	a.Touch(later)
	checkTimes(t, "Article", a.Created, a.Updated, a.Timestamps)
	if a.Revision != 2 {
		t.Errorf("Article: Revision = %d after two calls of Touch, want 2", a.Revision)
	}
}

func TestComment(t *testing.T) {
	checkTouch(t, "Comment")
	c := Comment{Text: "Nice work"}
	c.Touch(first)
	c.Touch(later)
	checkTimes(t, "Comment", c.Created, c.Updated, c.Timestamps)
}
