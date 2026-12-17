package variables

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

func TestDefaults(t *testing.T) {
	retries, endpoint, verbose := Defaults()
	if retries != 0 {
		t.Errorf("retries = %d, want the zero value of int, 0", retries)
	}
	if endpoint != "https://api.example.com" {
		t.Errorf("endpoint = %q, want %q", endpoint, "https://api.example.com")
	}
	if verbose {
		t.Errorf("verbose = true, want the zero value of bool, false")
	}
}

// TestStartEmpty checks that retries and verbose are declared without a
// value, which is how Go code says "start at the zero value".
func TestStartEmpty(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "variables.go", nil, 0)
	if err != nil {
		t.Fatalf("parsing variables.go: %v", err)
	}
	var body *ast.BlockStmt
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "Defaults" {
			body = fn.Body
		}
	}
	if body == nil {
		t.Fatal("Defaults not found in variables.go")
	}

	empty := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Values) > 0 {
			return true
		}
		for _, name := range spec.Names {
			empty[name.Name] = true
		}
		return true
	})
	for _, name := range []string{"retries", "verbose"} {
		if !empty[name] {
			t.Errorf("%s is not declared as a variable with no value", name)
		}
	}
}
