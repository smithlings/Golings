package gocmp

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
	"strings"
	"testing"
	"time"
)

func profile() Profile {
	return Profile{
		Handle:    "ada",
		Name:      "Ada Lovelace",
		Tags:      []string{"math"},
		Settings:  map[string]string{"theme": "dark"},
		UpdatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func TestSameIgnoresUpdatedAt(t *testing.T) {
	a, b := profile(), profile()
	b.UpdatedAt = b.UpdatedAt.Add(time.Hour)
	if !Same(a, b) {
		t.Errorf("profiles that differ only in UpdatedAt should be the same: reflect.DeepEqual compares every field")
	}
}

func TestSameEmptyIsNil(t *testing.T) {
	a, b := profile(), profile()
	a.Tags, b.Tags = nil, []string{}
	a.Settings, b.Settings = map[string]string{}, nil
	if !Same(a, b) {
		t.Errorf("nil and empty Tags/Settings should compare equal: reflect.DeepEqual treats a nil slice or map as different from an empty one")
	}
}

func TestSameRealDifference(t *testing.T) {
	for field, change := range map[string]func(*Profile){
		"Handle":   func(p *Profile) { p.Handle = "ada2" },
		"Name":     func(p *Profile) { p.Name = "Augusta Ada King" },
		"Tags":     func(p *Profile) { p.Tags = []string{"math", "poetry"} },
		"Settings": func(p *Profile) { p.Settings = map[string]string{"theme": "light"} },
	} {
		a, b := profile(), profile()
		change(&b)
		if Same(a, b) {
			t.Errorf("profiles with a different %s reported as the same", field)
		}
		if Diff(a, b) == "" {
			t.Errorf("Diff of profiles with a different %s is empty", field)
		}
	}
}

func TestDiff(t *testing.T) {
	a, b := profile(), profile()
	b.UpdatedAt = time.Now()
	if d := Diff(a, b); d != "" {
		t.Errorf("Diff of equal profiles = %q, want \"\"", d)
	}
	b.Name = "Augusta Ada King"
	d := Diff(a, b)
	if !strings.Contains(d, `"Ada Lovelace"`) || !strings.Contains(d, `"Augusta Ada King"`) {
		t.Errorf("Diff should be a -want +got report showing both names, got:\n%s", d)
	}
}

// TestUsesGoCmp parses gocmp.go and wants Same to call cmp.Equal and Diff to
// call cmp.Diff, so a blank import or a hand-written comparison does not pass.
func TestUsesGoCmp(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "gocmp.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	name := ""
	for _, imp := range f.Imports {
		if imp.Path.Value == `"github.com/google/go-cmp/cmp"` {
			name = "cmp"
			if imp.Name != nil {
				name = imp.Name.Name
			}
		}
	}
	if name == "" || name == "_" || name == "." {
		t.Fatalf("gocmp.go does not import github.com/google/go-cmp/cmp by name. Comparing by hand may behave correctly, but this exercise teaches go-cmp")
	}
	calls := map[string]map[string]bool{}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		calls[fn.Name.Name] = map[string]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == name {
					calls[fn.Name.Name][sel.Sel.Name] = true
				}
			}
			return true
		})
	}
	if !calls["Same"]["Equal"] {
		t.Errorf("Same does not call cmp.Equal. Its behaviour may be fine, but this exercise teaches go-cmp")
	}
	if !calls["Diff"]["Diff"] {
		t.Errorf("Diff does not call cmp.Diff. Its report may be fine, but this exercise teaches go-cmp")
	}
}
