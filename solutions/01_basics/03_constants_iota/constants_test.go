package constants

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

func TestLevels(t *testing.T) {
	want := []Level{Unknown, Debug, Info, Notice, Warn, Critical}
	for i, got := range want {
		if int(got) != i {
			t.Errorf("level at position %d = %d, want %d", i, got, i)
		}
	}
	var unset Level
	if unset != Unknown {
		t.Errorf("the zero value of Level should be Unknown")
	}
}

func TestWakesSomebody(t *testing.T) {
	for _, tt := range []struct {
		name  string
		level Level
		want  bool
	}{
		{"Unknown", Unknown, false}, {"Debug", Debug, false}, {"Info", Info, false}, {"Notice", Notice, false},
		{"Warn", Warn, true}, {"Critical", Critical, true},
	} {
		if got := WakesSomebody(tt.level); got != tt.want {
			t.Errorf("WakesSomebody(%s) = %t, want %t: %s is now number %d", tt.name, got, tt.want, tt.name, tt.level)
		}
	}
}

// TestNoNumber reads constants.go: WakesSomebody has to survive the next new level.
func TestNoNumber(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "constants.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "WakesSomebody" {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.INT {
				t.Errorf("WakesSomebody contains the number %s. The next level in the middle changes which level that is, so use the name of the level", lit.Value)
			}
			return true
		})
	}
}

// TestIota reads constants.go: iota has to do the numbering, not you.
func TestIota(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "constants.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	usesIota := false
	ast.Inspect(file, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "iota" {
			usesIota = true
		}
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, value := range spec.Values {
			if lit, ok := value.(*ast.BasicLit); ok && lit.Value != "0" && i < len(spec.Names) {
				t.Errorf("%s is numbered by hand, as %s. Let iota count, so that a level added in the middle renumbers the rest", spec.Names[i].Name, lit.Value)
			}
		}
		return true
	})
	if !usesIota {
		t.Error("constants.go does not use iota, want an iota block")
	}
}
