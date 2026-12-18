package receipt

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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLine(t *testing.T) {
	got, err := Line("espresso", "2.50")
	if err != nil || got != "espresso €2.50" {
		t.Errorf(`Line("espresso", "2.50") = %q, %v, want "espresso €2.50" and nil`, got, err)
	}
}

func TestPackageName(t *testing.T) {
	if _, err := os.Stat("utils"); err == nil {
		t.Errorf("the utils/ directory still exists: name the package for what it provides (money)")
	}
	names, _ := filepath.Glob("money/*.go")
	if len(names) == 0 {
		t.Fatalf("no money/ package yet")
	}
	fset := token.NewFileSet()
	for _, name := range names {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		if file.Name.Name != "money" {
			t.Errorf("%s: package clause is %q, want money", name, file.Name.Name)
		}
		for _, decl := range file.Scope.Objects {
			// Only exported names matter: callers never write the others.
			if ast.IsExported(decl.Name) && strings.Contains(strings.ToLower(decl.Name), "money") {
				t.Errorf("%s stutters: callers would write money.%s", decl.Name, decl.Name)
			}
		}
	}
}
