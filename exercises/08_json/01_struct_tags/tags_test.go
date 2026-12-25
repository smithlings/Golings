package tags

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse([]byte(`{"host": "db.internal", "port": 5432, "use_tls": true}`))
	if err != nil {
		t.Fatalf("Parse returned %v", err)
	}
	want := Server{Host: "db.internal", Port: 5432, TLS: true}
	if got != want {
		t.Errorf("Parse = %+v, want %+v: is every key mapped to a field?", got, want)
	}
}

func TestSample(t *testing.T) {
	got, err := Parse([]byte(Sample))
	if err != nil {
		t.Fatalf("Sample is not JSON: %v\n%s", err, Sample)
	}
	want := Server{Host: "localhost", Port: 8443, TLS: true}
	if got != want {
		t.Errorf("Sample gives %+v, want %+v. Sample is\n%s", got, want, Sample)
	}
}

// A note on the check below. It reads your source code to look for one way
// of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and the check still rejects it, the check is at fault, not you. This kind
// of judgement is hard to grade by machine, and we are sorry for the
// trouble. To move on, comment out your version, copy ours from solutions/
// at the same path, and compare the two. Seeing what we were going for, and
// where you disagree with it, is part of the lesson.

// TestSampleIsRaw reads tags.go and looks for \" in Sample.
func TestSampleIsRaw(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "tags.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		value, ok := n.(*ast.ValueSpec)
		if !ok || value.Names[0].Name != "Sample" {
			return true
		}
		ast.Inspect(value, func(n ast.Node) bool {
			if text, ok := n.(*ast.BasicLit); ok && strings.HasPrefix(text.Value, `"`) && strings.Contains(text.Value, `\"`) {
				t.Error("Sample has \\\" in normal quotes. Write the JSON in backquotes, without the backslashes")
			}
			return true
		})
		return true
	})
}
