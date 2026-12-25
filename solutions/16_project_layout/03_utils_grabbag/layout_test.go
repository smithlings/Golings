package grabbag

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const project = "testdata/project"

// function is one that takes a string, in a package of the project that is not a command.
type function struct {
	dir, pkg, name string
	returns        string
}

func (f function) String() string { return f.pkg + "." + f.name }

func functions(t *testing.T, pkgs map[string]string) (all []function) {
	t.Helper()
	for _, dir := range slices.Sorted(maps.Keys(pkgs)) {
		if pkgs[dir] == "main" {
			continue
		}
		files, _ := filepath.Glob(filepath.Join(project, dir, "*.go"))
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Type.Params.NumFields() != 1 || f.Type.Results.NumFields() != 1 || typeName(f.Type.Params.List[0].Type) != "string" {
					continue
				}
				all = append(all, function{dir, pkgs[dir], f.Name.Name, typeName(f.Type.Results.List[0].Type)})
			}
		}
	}
	return all
}

func typeName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.ArrayType:
		if e.Len == nil {
			return "[]" + typeName(e.Elt)
		}
	}
	return "another type"
}

// call runs each function in a copy of the project and returns what it makes of text.
func call(t *testing.T, all []function, text string) []string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(project)); err != nil {
		t.Fatal(err)
	}
	module := strings.TrimSpace(gotool.Run(t, dir, "list", "-m"))
	var imports, calls strings.Builder
	for i, f := range all {
		fmt.Fprintf(&imports, "import p%d %q\n", i, module+"/"+f.dir)
		fmt.Fprintf(&calls, "\tfmt.Printf(\"%%q\\n\", p%d.%s(%q))\n", i, f.name, text)
	}
	code := "package main\n\nimport \"fmt\"\n" + imports.String() + "\nfunc main() {\n" + calls.String() + "}\n"
	probe := filepath.Join(dir, "cmd", "probe")
	if err := os.MkdirAll(probe, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(probe, "main.go"), []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}
	return strings.Split(gotool.Run(t, dir, "run", "./cmd/probe"), "\n")
}

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	gotool.Run(t, project, "vet", "./...")
	pkgs := gotool.Packages(t, project)
	for dir, name := range pkgs {
		if name == "main" {
			continue
		}
		if !strings.HasPrefix(dir, "internal/") {
			t.Errorf("%s/ is not under internal/, where the packages of an application belong", dir)
		}
		if name != "util" && name != "utils" && strings.Contains(name, "util") { // CheckLayout knows these two
			t.Errorf("%s/: the name %s does not say what the package does", dir, name)
		}
	}

	var exported, words []function
	for _, f := range functions(t, pkgs) {
		if f.returns == "[]string" {
			words = append(words, f)
		}
		if !ast.IsExported(f.name) {
			continue
		}
		if strings.Contains(strings.ToLower(f.name), strings.ToLower(f.pkg)) {
			t.Errorf("%v says %s twice, and the package name is already part of each call", f, f.pkg)
		}
		if f.returns == "string" {
			exported = append(exported, f)
		}
	}
	if len(words) != 1 {
		t.Errorf("%d functions take a string and return a []string: %v, want Words there once, and both of the others call it", len(words), words)
	}

	long := strings.Repeat("Go ", 450)
	var slug, reading []function
	for i, got := range call(t, exported, long)[:len(exported)] {
		switch got {
		case fmt.Sprintf("%q", strings.ToLower(strings.ReplaceAll(strings.TrimSpace(long), " ", "-"))):
			slug = append(slug, exported[i])
		case `"3 min read"`:
			reading = append(reading, exported[i])
		}
	}
	if len(slug) != 1 {
		t.Errorf("exported functions that make a slug from a title, string in and string out: %v, want one", slug)
	}
	if len(reading) != 1 {
		t.Errorf("exported functions that estimate the reading time of a text, string in and string out: %v, want one", reading)
	}
	if len(slug) == 1 && len(reading) == 1 && slug[0].dir == reading[0].dir {
		t.Errorf("%v and %v are both in %s/: that is still a grab bag, with a new name", slug[0], reading[0], slug[0].dir)
	}
}

func TestRuns(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	got := gotool.Run(t, project, "run", ".")
	if want := "/posts/why-go-has-no-src-folder (1 min read)\n"; got != want {
		t.Errorf("go run . printed %q, want %q", got, want)
	}
}
