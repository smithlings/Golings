// Code review keeps flagging exported functions without a doc comment, one
// at a time. A program that lists them all takes less time than the next
// review round. Go's own parser is in the standard library: go/parser turns
// a file into a syntax tree (go/ast), with comments when you ask for them,
// and each *ast.FuncDecl has the comment directly above it in fn.Doc:
//
//	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
//	if fn, ok := decl.(*ast.FuncDecl); ok && fn.Doc != nil { ... }
//
// The question is what "needs a doc comment" means. Think of what go doc
// shows a user of the package.
//
// TODO:
//  1. Undocumented reports exactly the functions and methods in
//     testdata/corpus that go doc would show with no documentation.
package missingdocs

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Undocumented returns "file.go:Name" for each function in the .go files of
// dir that needs a doc comment and has none. Methods are named
// "Type.Method". Test files are skipped. The result is sorted.
func Undocumented(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !missing(fn) {
				continue
			}
			full := fn.Name.Name
			if recv := receiver(fn); recv != "" {
				full = recv + "." + full
			}
			out = append(out, name+":"+full)
		}
	}
	slices.Sort(out)
	return out, nil
}

// missing reports whether fn needs a doc comment and has none.
func missing(fn *ast.FuncDecl) bool {
	if !ast.IsExported(fn.Name.Name) {
		return false
	}
	if recv := receiver(fn); recv != "" && !ast.IsExported(recv) {
		return false
	}
	return fn.Doc == nil || strings.TrimSpace(fn.Doc.Text()) == ""
}

// receiver returns the name of fn's receiver type, without * or type
// parameters, or "" when fn is not a method.
func receiver(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	typ := fn.Recv.List[0].Type
	if star, ok := typ.(*ast.StarExpr); ok {
		typ = star.X
	}
	switch t := typ.(type) {
	case *ast.IndexExpr:
		typ = t.X
	case *ast.IndexListExpr:
		typ = t.X
	}
	if id, ok := typ.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}
