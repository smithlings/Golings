// Chapter 10's rule: wrap an error with %w when callers may need the cause,
// or errors.Is cannot see through it. testdata/corpus is a small order
// service, and review keeps finding fmt.Errorf calls in it that format an
// error with %v or %s. A checker that finds them all needs types, not
// names: a variable called err can be a string. go/types type-checks
// parsed files and records the type of every expression in an Info:
//
//	tv := info.Types[expr] // tv.Type is the type, tv.Value a constant's value
//	types.Implements(tv.Type, errorType)
//
// A checker reports patterns, not bugs: not every finding needs a change.
//
// TODO:
//  1. Unwrapped reports exactly the unwrapped errors in testdata/corpus.
//  2. ANSWER, next to this file, lists the findings that break behaviour in
//     the corpus, one "file.go:line" per line.
package mixedwrapcheck

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

// Unwrapped type-checks the package in dir and returns "file.go:line" for
// each fmt.Errorf call that formats an error without wrapping it, sorted.
func Unwrapped(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse: %w", err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if _, err := conf.Check(dir, fset, files, info); err != nil {
		return nil, fmt.Errorf("type-check %s: %w", dir, err)
	}
	var out []string
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !isErrorf(call, info) || len(call.Args) == 0 {
				return true
			}
			format, ok := formatString(call, info)
			if ok && !strings.Contains(format, "%w") && formatsError(call, info) {
				pos := fset.Position(call.Pos())
				out = append(out, fmt.Sprintf("%s:%d", filepath.Base(pos.Filename), pos.Line))
			}
			return true
		})
	}
	slices.Sort(out)
	return out, nil
}

// isErrorf reports whether call calls fmt.Errorf.
func isErrorf(call *ast.CallExpr, info *types.Info) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	return ok && fn.FullName() == "fmt.Errorf"
}

// formatString returns the format argument of call when it is a constant,
// whether written inline or declared elsewhere.
func formatString(call *ast.CallExpr, info *types.Info) (string, bool) {
	tv := info.Types[call.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

// formatsError reports whether any argument after the format is an error.
func formatsError(call *ast.CallExpr, info *types.Info) bool {
	for _, arg := range call.Args[1:] {
		if t := info.Types[arg].Type; t != nil && types.Implements(t, errorType) {
			return true
		}
	}
	return false
}
