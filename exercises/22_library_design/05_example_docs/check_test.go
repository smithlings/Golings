package money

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
	"strings"
	"testing"
)

func TestExamplesDocumentTheAPI(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "example_test.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	found := make(map[string]*doc.Example)
	for _, ex := range doc.Examples([]*ast.File{f}...) {
		found[ex.Name] = ex
	}
	for name, what := range map[string]string{
		"Parse":        "ExampleParse documents Parse",
		"Money_String": "ExampleMoney_String documents the String method of Money",
	} {
		ex, ok := found[name]
		switch {
		case !ok:
			t.Errorf("example_test.go has no Example%s: %s", name, what)
		case ex.Output == "" && !ex.EmptyOutput:
			t.Errorf("Example%s has no // Output: comment, so go test compiles it but never runs it", name)
		}
	}
	if ex, ok := found["Money_String"]; ok && !strings.Contains(ex.Output, "-") {
		t.Errorf("ExampleMoney_String output %q shows no negative amount", ex.Output)
	}
}
