package tally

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
	"strings"
	"testing"
	"unicode"
)

func TestZeroValue(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Add on a zero Tally panicked: %v. A caller who writes var t Tally gets a value that does not work. A nil map can be read but not written to", r)
		}
	}()
	var tl Tally
	if got := tl.Count("cpu"); got != 0 {
		t.Errorf("zero Tally: Count(%q) = %d, want 0", "cpu", got)
	}
	for _, name := range []string{"cpu", "disk", "cpu"} {
		tl.Add(name)
	}
	tests := []struct {
		name string
		want int
	}{
		{"cpu", 2},
		{"disk", 1},
		{"net", 0},
	}
	for _, tc := range tests {
		if got := tl.Count(tc.name); got != tc.want {
			t.Errorf("Count(%q) = %d, want %d", tc.name, got, tc.want)
		}
	}
	totaler, ok := any(&tl).(interface{ Total() int })
	if !ok {
		t.Fatal("*Tally has no method Total() int")
	}
	if got := totaler.Total(); got != 3 {
		t.Errorf("Total() = %d, want 3", got)
	}
}

// TestIdioms reads tally.go and reports habits brought over from Java.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "tally.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name := fn.Name.Name
		line := fset.Position(fn.Pos()).Line
		if fn.Recv != nil {
			for _, prefix := range []string{"Get", "Set"} {
				rest, found := strings.CutPrefix(name, prefix)
				if found && rest != "" && unicode.IsUpper(rune(rest[0])) {
					t.Errorf("line %d: method %s is a Java-style accessor; the %s prefix tells a Go reader nothing. Effective Go names a getter for its field, and a field that is only assigned needs no setter", line, name, prefix)
				}
			}
			continue
		}
		if strings.HasPrefix(name, "New") && fn.Type.Params.NumFields() == 0 {
			t.Errorf("line %d: %s takes no arguments, so it is a constructor for a type whose zero value should already work", line, name)
		}
	}
}
