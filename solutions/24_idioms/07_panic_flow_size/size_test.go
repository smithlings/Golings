package size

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

func TestParseSize(t *testing.T) {
	tests := []struct {
		in      string
		want    int64
		wantErr bool
		tooBig  bool // the number fits into an int64, the number of bytes does not
	}{
		{"10KB", 10 << 10, false, false},
		{"2GB", 2 << 30, false, false},
		{"0MB", 0, false, false},
		{"7B", 7, false, false},
		{"512", 512, false, false},
		{"1", 1, false, false},
		{"", 0, true, false},
		{"KB", 0, true, false},
		{"10TB", 0, true, false},
		{"10kb", 0, true, false},
		{"99999999999999999999B", 0, true, false},
		{"8589934591GB", 8589934591 << 30, false, false}, // the most that fits
		{"8589934592GB", 0, true, true},
		{"17179869185GB", 0, true, true}, // would wrap around to 1GB
	}
	for _, tc := range tests {
		got, err := ParseSize(tc.in)
		switch {
		case tc.tooBig && err == nil:
			t.Errorf("ParseSize(%q) = %d, nil error, want an error. The number fits into an int64, but the number times the unit does not", tc.in, got)
		case tc.wantErr && err == nil:
			t.Errorf("ParseSize(%q) = %d, nil error, want an error. The recover that turns your planned panic into an error also catches panics you did not plan, such as an index out of range, and hides them", tc.in, got)
		case !tc.wantErr && err != nil:
			t.Errorf("ParseSize(%q) error = %v, want %d", tc.in, err, tc.want)
		case got != tc.want:
			t.Errorf("ParseSize(%q) = %d, want %d. A panic nobody planned, such as an index out of range, was caught by the same recover and turned into a quiet wrong answer", tc.in, got, tc.want)
		}
	}
}

// TestIdioms reads size.go and reports panic and recover.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "size.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := call.Fun.(*ast.Ident); ok && (id.Name == "panic" || id.Name == "recover") {
			t.Errorf("line %d: %s is used to report bad input. A recover that turns panics into errors also catches the panics nobody planned",
				fset.Position(call.Pos()).Line, id.Name)
		}
		return true
	})
}
