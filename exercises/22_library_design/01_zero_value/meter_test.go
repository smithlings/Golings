package zerovalue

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

// noPanic turns a panic in the test into a failure that explains it.
func noPanic(t *testing.T, what string) {
	t.Helper()
	if r := recover(); r != nil {
		t.Errorf("%s panicked: %v. A zero Meter holds a nil map: reading it is fine, writing to it panics, so Add has to make the map the first time it writes", what, r)
	}
}

func TestZeroMeter(t *testing.T) {
	defer noPanic(t, "Add on a zero Meter")
	var m Meter
	if got := m.Count("GET /orders"); got != 0 {
		t.Errorf("zero Meter: Count = %d, want 0", got)
	}
	m.Add("GET /orders")
	m.Add("GET /orders")
	m.Add("POST /orders")
	if got := m.Count("GET /orders"); got != 2 {
		t.Errorf(`Count("GET /orders") = %d, want 2`, got)
	}
	if got := m.Count("POST /orders"); got != 1 {
		t.Errorf(`Count("POST /orders") = %d, want 1`, got)
	}
}

func TestEmbeddedMeter(t *testing.T) {
	defer noPanic(t, "Add on a Meter inside another struct")
	// A caller's own type with a Meter inside, never initialised.
	var srv struct {
		Name  string
		Stats Meter
	}
	srv.Stats.Add("GET /health")
	if got := srv.Stats.Count("GET /health"); got != 1 {
		t.Errorf("embedded Meter: Count = %d, want 1", got)
	}
}

func TestNoConstructor(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "meter.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "NewMeter" {
			t.Errorf("meter.go still has NewMeter: once the zero value works, a constructor is one more name to learn and nothing more")
		}
	}
}
