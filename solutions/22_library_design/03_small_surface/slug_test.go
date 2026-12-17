package slug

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
	"go/doc"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestMake(t *testing.T) {
	tests := []struct{ title, want string }{
		{"Go 1.27 Released!", "go-1-27-released"},
		{"  Hello,   World  ", "hello-world"},
		{"Crème brûlée recipe", "crème-brûlée-recipe"},
		{"---", ""},
	}
	for _, tt := range tests {
		if got := Make(tt.title); got != tt.want {
			t.Errorf("Make(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}

// exported lists every exported top-level name in slug.go, the way
// go doc sees them.
func exported(t *testing.T) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "slug.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{f}, "example.com/slug")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, v := range slices.Concat(pkg.Consts, pkg.Vars) {
		names = append(names, v.Names...)
	}
	for _, fn := range pkg.Funcs {
		names = append(names, fn.Name)
	}
	for _, ty := range pkg.Types {
		names = append(names, ty.Name)
	}
	slices.Sort(names)
	return names
}

func TestExportedSurface(t *testing.T) {
	got := exported(t)
	want := []string{"Make"}
	if !slices.Equal(got, want) {
		t.Errorf("slug.go exports %v, want only %v: every extra name is one you can never change. Rename the helpers and the constant to start with a lower-case letter", got, want)
	}
}
