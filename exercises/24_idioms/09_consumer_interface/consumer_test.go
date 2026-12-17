package consumerinterface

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
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const shop = "testdata/shop"

// parseDir parses the .go files in dir, test files or the others.
func parseDir(t *testing.T, dir string, tests bool) []*ast.File {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") != tests {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	return files
}

// interfaces returns the interface types declared in files: name to methods.
func interfaces(files []*ast.File) map[string][]string {
	out := map[string][]string{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			it, ok := ts.Type.(*ast.InterfaceType)
			if !ok {
				return true
			}
			var methods []string
			for _, m := range it.Methods.List {
				for _, name := range m.Names {
					methods = append(methods, name.Name)
				}
				if len(m.Names) == 0 {
					methods = append(methods, "(embedded)")
				}
			}
			out[ts.Name.Name] = methods
			return true
		})
	}
	return out
}

// methodSets returns the methods declared in files, by receiver type.
func methodSets(files []*ast.File) map[string][]string {
	out := map[string][]string{}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil {
				continue
			}
			typ := fd.Recv.List[0].Type
			if star, ok := typ.(*ast.StarExpr); ok {
				typ = star.X
			}
			if id, ok := typ.(*ast.Ident); ok {
				out[id.Name] = append(out[id.Name], fd.Name.Name)
			}
		}
	}
	return out
}

func TestShopBuildsAndPasses(t *testing.T) {
	env := []string{"GOPROXY=off"}
	if out, err := gotool.Try(shop, env, "vet", "./..."); err != nil {
		t.Fatalf("the shop module does not build:\n%s", out)
	}
	if out, err := gotool.Try(shop, env, "test", "./..."); err != nil {
		t.Fatalf("the shop module's tests fail:\n%s", out)
	}
	out, err := gotool.Try(shop, env, "run", ".")
	if err != nil {
		t.Fatalf("go run . in the shop module failed:\n%s", out)
	}
	if got := strings.TrimSpace(out); got != "1200" {
		t.Errorf("shop printed %q, want 1200", got)
	}
}

func TestProducerExportsNoInterface(t *testing.T) {
	files := parseDir(t, filepath.Join(shop, "store"), false)
	ifaces := interfaces(files)
	for name, methods := range ifaces {
		if ast.IsExported(name) {
			t.Errorf("store exports interface %s with %d methods: the package that implements a type is defining the abstraction for every caller", name, len(methods))
		}
	}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Name.Name != "NewStore" || fd.Type.Results == nil {
				continue
			}
			for _, r := range fd.Type.Results.List {
				if id, ok := r.Type.(*ast.Ident); ok && ifaces[id.Name] != nil {
					t.Errorf("store.NewStore returns interface %s: callers cannot see the type they get", id.Name)
				}
			}
		}
	}
	for name, methods := range methodSets(files) {
		if strings.HasPrefix(name, "Mock") || strings.HasPrefix(name, "Fake") {
			t.Errorf("store ships %s with %d methods for other packages' tests", name, len(methods))
		}
	}
}

func TestConsumerDeclaresSmallInterface(t *testing.T) {
	dir := filepath.Join(shop, "billing")
	ifaces := interfaces(parseDir(t, dir, false))
	if len(ifaces) == 0 {
		t.Fatal("billing declares no interface: it depends on what store chose to export, not on what it calls")
	}
	allowed := map[string]bool{}
	for name, methods := range ifaces {
		if len(methods) > 2 {
			t.Errorf("billing interface %s has %d methods, and billing calls 2: the bigger the interface, the weaker the abstraction", name, len(methods))
		}
		for _, m := range methods {
			allowed[m] = true
		}
	}
	fakes := methodSets(parseDir(t, dir, true))
	if len(fakes) == 0 {
		t.Fatal("billing's tests have no fake with methods")
	}
	// Only methods that copy store's API count: a test helper with its own
	// String or Reset is not a fake carrying store methods.
	storeMethods := map[string]bool{}
	for _, methods := range methodSets(parseDir(t, filepath.Join(shop, "store"), false)) {
		for _, m := range methods {
			storeMethods[m] = true
		}
	}
	for fake, methods := range fakes {
		for _, m := range methods {
			if storeMethods[m] && !allowed[m] {
				names := slices.Sorted(maps.Keys(allowed))
				t.Errorf("%s in billing_test.go implements %s, which no billing interface (%s) asks for: the fake is carrying methods billing never calls", fake, m, strings.Join(names, ", "))
			}
		}
	}
}
