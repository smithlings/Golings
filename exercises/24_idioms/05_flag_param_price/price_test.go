package price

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

func TestReceiptLine(t *testing.T) {
	tests := []struct {
		item  string
		cents int
		want  string
	}{
		{"Coffee", 320, "Coffee EUR 3.20"},
		{"Bagel", 5, "Bagel EUR 0.05"},
		{"Espresso machine", 49900, "Espresso machine EUR 499.00"},
		{"Laptop", 123456, "Laptop EUR 1234.56"},
		{"Server", 1250000, "Server EUR 12500.00"},
	}
	for _, tc := range tests {
		if got := ReceiptLine(tc.item, tc.cents); got != tc.want {
			t.Errorf("ReceiptLine(%q, %d) = %q, want %q", tc.item, tc.cents, got, tc.want)
		}
	}
}

func TestReportCell(t *testing.T) {
	tests := []struct {
		cents int
		want  string
	}{
		{0, "0.00"},
		{99999, "999.99"},
		{100000, "1,000.00"},
		{123456789, "1,234,567.89"},
	}
	for _, tc := range tests {
		if got := ReportCell(tc.cents); got != tc.want {
			t.Errorf("ReportCell(%d) = %q, want %q", tc.cents, got, tc.want)
		}
	}
}

// TestIdioms reads price.go and reports exported functions that take bool
// flags. An unexported helper with one is a smaller problem: its callers are
// all in this package, where a reader can see what the flag means.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "price.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !fn.Name.IsExported() {
			continue
		}
		for _, field := range fn.Type.Params.List {
			if id, ok := field.Type.(*ast.Ident); ok && id.Name == "bool" {
				for _, name := range field.Names {
					t.Errorf("line %d: %s takes the bool %s. At a call site it is a bare true or false, and nothing stops two of them being swapped",
						fset.Position(field.Pos()).Line, fn.Name.Name, name.Name)
				}
			}
		}
	}
}
