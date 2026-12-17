// Package donewhen checks that an exercise's "Done when:" line names
// everything its tests check.
//
// The check is a floor, not a proof. If a test calls an exported name from
// the exercise package, that name must appear in the "Done when:" text.
// Otherwise a learner can meet every stated goal and still fail. The check
// cannot tell whether the line describes the right behaviour. That still
// needs someone to read it next to the test.
package donewhen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const label = "Done when:"

// Report is the result for one exercise directory.
type Report struct {
	Found   bool     // a "Done when:" line exists
	Missing []string // exported names the tests use but the line leaves out
}

// Check reads the Go files in dir.
func Check(dir string) (Report, error) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Report{}, err
	}
	var text string
	declared := map[string]bool{}
	used := map[string]bool{}
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.ParseComments)
		if err != nil {
			return Report{}, err
		}
		if strings.HasSuffix(n, "_test.go") {
			ast.Inspect(f, func(node ast.Node) bool {
				if id, ok := node.(*ast.Ident); ok && id.IsExported() {
					used[id.Name] = true
				}
				return true
			})
			continue
		}
		for _, d := range f.Decls {
			for _, name := range declNames(d) {
				declared[name] = true
			}
		}
		for _, c := range f.Comments {
			if t := c.Text(); strings.Contains(t, label) {
				text += t[strings.Index(t, label):]
			}
		}
	}
	r := Report{Found: text != ""}
	if !r.Found {
		return r, nil
	}
	for name := range used {
		if declared[name] && !mentions(text, name) {
			r.Missing = append(r.Missing, name)
		}
	}
	slices.Sort(r.Missing)
	return r, nil
}

// declNames returns the exported top-level names a declaration introduces.
// Methods are left out, since a method is reached through a type that the
// line already has to name.
func declNames(d ast.Decl) []string {
	var names []string
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil && d.Name.IsExported() {
			names = append(names, d.Name.Name)
		}
	case *ast.GenDecl:
		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.ValueSpec:
				for _, n := range s.Names {
					if n.IsExported() {
						names = append(names, n.Name)
					}
				}
			case *ast.TypeSpec:
				if s.Name.IsExported() {
					names = append(names, s.Name.Name)
				}
			}
		}
	}
	return names
}

func mentions(text, name string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).MatchString(text)
}
