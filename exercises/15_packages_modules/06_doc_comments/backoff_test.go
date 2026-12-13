package backoff

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDelay(t *testing.T) {
	if got := Delay(3); got != 800*time.Millisecond {
		t.Errorf("Delay(3) = %v, want 800ms", got)
	}
	p := Policy{Base: time.Second, Max: 5 * time.Second}
	if got := p.Delay(4); got != 5*time.Second {
		t.Errorf("Policy.Delay(4) = %v, want the 5s ceiling", got)
	}
}

func TestDocComments(t *testing.T) {
	if _, err := os.Stat("doc.go"); err != nil {
		t.Errorf("doc.go is missing: put the package comment there")
	}
	fset := token.NewFileSet()
	names, _ := filepath.Glob("*.go")
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	pkg, err := doc.NewFromFiles(fset, files, "example.com/backoff")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(pkg.Doc, "Package backoff ") {
		t.Errorf("package comment = %q, want it to start with \"Package backoff \"", pkg.Doc)
	}
	check := func(name, comment string) {
		if !strings.HasPrefix(comment, name+" ") {
			t.Errorf("comment on %s = %q, want it to start with %q", name, comment, name+" ")
		}
	}
	for _, f := range pkg.Funcs {
		check(f.Name, f.Doc)
	}
	for _, typ := range pkg.Types {
		check(typ.Name, typ.Doc)
		for _, m := range typ.Methods {
			check(m.Name, m.Doc)
		}
	}
}
