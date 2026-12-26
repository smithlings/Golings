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
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// noPanic turns a panic in the test into a failure that explains it.
func noPanic(t *testing.T, what string) {
	if r := recover(); r != nil {
		t.Errorf("%s panicked: %v. A zero Meter holds a nil map: reading it is fine, writing to it panics", what, r)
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

// fill adds one request to each of n routes, /1 to /n.
func fill(m *Meter, n int) {
	for i := range n {
		m.Add(fmt.Sprintf("/%d", i+1))
	}
}

func TestZeroMaxRoutes(t *testing.T) {
	defer noPanic(t, "Add on a zero Meter")
	var m Meter
	fill(&m, 103)
	if first, last, other := m.Count("/1"), m.Count("/100"), m.Count("other"); first != 1 || last != 1 || other != 3 {
		t.Errorf("after one request to each of 103 routes, a zero Meter has %d for the first, %d for route 100 and %d for other, want 1, 1 and 3: a MaxRoutes of 0 means 100", first, last, other)
	}
}

func TestMaxRoutes(t *testing.T) {
	defer noPanic(t, "Add on a Meter with only MaxRoutes set")
	m := Meter{MaxRoutes: 2}
	fill(&m, 3)
	if got := m.Count("other"); got != 1 {
		t.Errorf("3 routes in a Meter with MaxRoutes 2: %d requests under other, want 1", got)
	}
	m.Add("/1")
	if got := m.Count("/1"); got != 2 {
		t.Errorf("a second request to /1, which the full Meter already has: Count = %d, want 2", got)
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

func TestRouteNamedOther(t *testing.T) {
	defer noPanic(t, "Add on a Meter with only MaxRoutes set")
	m := Meter{MaxRoutes: 1}
	m.Add("other")
	m.Add("/1")
	if other, first := m.Count("other"), m.Count("/1"); other != 1 || first != 1 {
		t.Errorf("after Add(other) and Add(/1) with MaxRoutes 1: %d for other and %d for /1, want 1 and 1: other takes no place, and no request may get lost", other, first)
	}
}
