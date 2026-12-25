package literals

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestDefault(t *testing.T) {
	got := Default()
	want := Server{Name: "dev", Host: "localhost", Port: 8080}
	if got != want {
		t.Errorf("Default() = %+v, want %+v", got, want)
	}
}

func TestLogLine(t *testing.T) {
	for _, tt := range []struct {
		server Server
		want   string
	}{
		{Server{Name: "dev", Host: "localhost", Port: 8080}, "start {Name:dev Host:localhost Port:8080 TLS:false}"},
		{Server{Host: "shop.example", Port: 443, TLS: true}, "start {Name: Host:shop.example Port:443 TLS:true}"},
	} {
		if got := LogLine(tt.server); got != tt.want {
			t.Errorf("LogLine returned\n\t%s\nwant\n\t%s", got, tt.want)
		}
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

// TestNamedFields reads literals.go and reports any Server literal that
// lists values by position instead of by field name.
func TestNamedFields(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "literals.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		if id, ok := lit.Type.(*ast.Ident); !ok || id.Name != "Server" {
			return true
		}
		for _, elt := range lit.Elts {
			if _, keyed := elt.(*ast.KeyValueExpr); !keyed {
				t.Errorf("%s: Server literal lists values by position, name each field", fset.Position(lit.Pos()))
				break
			}
		}
		return true
	})
}
