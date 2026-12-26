package session

// This file grades your tests. You can read it, but don't edit it.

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
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckExpiryIsFast(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", "-timeout", "1s", "-run", "^TestExpiry$", ".")
	out, err := cmd.CombinedOutput()
	switch {
	case strings.Contains(string(out), "test timed out"):
		t.Error("TestExpiry takes longer than 1s, want it to finish at once: its sleeps wait on the real clock")
	case err != nil:
		t.Errorf("TestExpiry failed:\n%s", out)
	case strings.Contains(string(out), "--- SKIP: TestExpiry"):
		t.Errorf("TestExpiry was skipped, want it to run:\n%s", out)
	case !strings.Contains(string(out), "--- PASS: TestExpiry"):
		t.Errorf("no test named TestExpiry ran in session_test.go:\n%s", out)
	}
}

// TestCheckUsesSynctest wants TestExpiry to run inside synctest.Test, so
// shortening the sleeps and the ttl does not pass. The exercise keeps the
// real durations: 2s ttl, checks at 1.5s and 3s.
func TestCheckUsesSynctest(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "session_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Test" {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "synctest" {
				found = true
			}
		}
		return true
	})
	if !found {
		t.Error("session_test.go does not call synctest.Test. A test that is fast some other way may be fine, but this exercise teaches synctest's fake clock")
	}
}

// TestCheckCatchesMutants runs TestExpiry against the broken stores in
// testdata/mutantN/session.go. Each one must make it fail.
func TestCheckCatchesMutants(t *testing.T) {
	test, err := os.ReadFile("session_test.go")
	if err != nil {
		t.Fatal(err)
	}
	mutants := map[string]string{
		"mutant1": "sessions never expire",
		"mutant2": "sessions expire after half their ttl",
	}
	for tag, broken := range mutants {
		src, err := os.ReadFile(filepath.Join("testdata", tag, "session.go"))
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		files := map[string][]byte{
			"go.mod":          []byte("module session\n\ngo 1.27\n"),
			"session.go":      src,
			"session_test.go": test,
		}
		for name, data := range files {
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-timeout", "10s", "-run", "^TestExpiry$", ".")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		switch {
		case err != nil && !strings.Contains(string(out), "--- FAIL: TestExpiry"):
			t.Errorf("%s: go test did not run TestExpiry:\n%s", tag, out)
		case err == nil:
			t.Errorf("%s survived: TestExpiry passes on a store where %s, want it to fail", tag, broken)
		}
	}
}
