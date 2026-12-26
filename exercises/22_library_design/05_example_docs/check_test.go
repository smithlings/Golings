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
	"encoding/json"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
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

// An example proves something only if it breaks when the code does.
func TestExamplesCatchMutants(t *testing.T) {
	for _, m := range []struct{ example, from, to, what string }{
		{"ExampleParse", "Money{Cents: n,", "Money{Cents: n / 100,", "a Parse that loses the cents"},
		{"ExampleMoney_String", `sign, c = "-",`, `sign, c = "",`, "a String that loses the minus sign"},
	} {
		if !mutantFails(t, "^"+m.example+"$", "money.go", m.from, m.to) {
			t.Errorf("%s still passes on %s, want it to call the code it documents and print the result", m.example, m.what)
		}
	}
}

// mutantFails runs the tests that match run against a broken copy of file, in
// which the code from is replaced with to, and reports whether they failed.
func mutantFails(t *testing.T, run, file, from, to string) bool {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(src), from) != 1 {
		t.Fatalf("%s does not contain %q once. Put its code back as it was: only the tests need to change", file, from)
	}
	dir := t.TempDir()
	mutant, overlay := filepath.Join(dir, "mutant.go"), filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(mutant, []byte(strings.Replace(string(src), from, to, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]any{"Replace": map[string]string{abs: mutant}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overlay, data, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-timeout=10s", "-overlay="+overlay, "-run", run, ".").CombinedOutput()
	if err != nil && !strings.Contains(string(out), "--- FAIL") && !strings.Contains(string(out), "test timed out") {
		t.Fatalf("go test did not run:\n%s", out)
	}
	return err != nil
}
