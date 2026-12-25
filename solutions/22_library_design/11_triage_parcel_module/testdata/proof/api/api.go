// Package api compiles the code of a shop against a version of parcel.
package api

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
)

// std remembers the packages that it has loaded.
var std = importer.ForCompiler(token.NewFileSet(), "source", nil)

type imports struct {
	parcel *types.Package
}

func (i imports) Import(path string) (*types.Package, error) {
	if path == "parcel" {
		return i.parcel, nil
	}
	return std.Import(path)
}

// Compile type-checks shop, a file that imports "parcel", against the code.go in
// dir. It returns the first error in the shop's code.
func Compile(dir, shop string) error {
	fset := token.NewFileSet()
	i := imports{}
	conf := types.Config{Importer: i}
	file, err := parser.ParseFile(fset, dir+"/code.go", nil, 0)
	if err != nil {
		return err
	}
	if i.parcel, err = conf.Check("parcel", fset, []*ast.File{file}, nil); err != nil {
		return err
	}
	conf.Importer = i
	if file, err = parser.ParseFile(fset, "shop.go", shop, 0); err != nil {
		return err
	}
	_, err = conf.Check("shop", fset, []*ast.File{file}, nil)
	return err
}
