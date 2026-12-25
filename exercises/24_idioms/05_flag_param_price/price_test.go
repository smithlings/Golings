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
	"go/types"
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
		{"Refund", -1, "Refund EUR -0.01"},
		{"Return", -320, "Return EUR -3.20"},
		{"Credit", -123456, "Credit EUR -1234.56"},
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
		{-1, "-0.01"},
		{-100000, "-1,000.00"},
		{-123456789, "-1,234,567.89"},
	}
	for _, tc := range tests {
		if got := ReportCell(tc.cents); got != tc.want {
			t.Errorf("ReportCell(%d) = %q, want %q", tc.cents, got, tc.want)
		}
	}
}

// TestIdioms reads price.go and reports every function or method, exported or
// not, that takes a bool parameter. Callers of an unexported helper are in
// this package, but the flag is just as unreadable at those call sites.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "price.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Resolving types sees through "type flag bool". Errors are ignored: no
	// importer is set, so imports fail, but types declared here still resolve.
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Error: func(error) {}}
	conf.Check("price", fset, []*ast.File{file}, info)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		for _, field := range fn.Type.Params.List {
			typ := field.Type
			if variadic, ok := typ.(*ast.Ellipsis); ok {
				typ = variadic.Elt
			}
			tv, ok := info.Types[typ]
			if !ok {
				continue
			}
			if b, ok := tv.Type.Underlying().(*types.Basic); !ok || b.Kind() != types.Bool {
				continue
			}
			line := fset.Position(field.Pos()).Line
			if len(field.Names) == 0 {
				t.Errorf("line %d: %s takes an unnamed bool. At a call site it is a bare true or false, and nothing stops two of them being swapped", line, fn.Name.Name)
			}
			for _, name := range field.Names {
				t.Errorf("line %d: %s takes the bool %s. At a call site it is a bare true or false, and nothing stops two of them being swapped",
					line, fn.Name.Name, name.Name)
			}
		}
	}
}
