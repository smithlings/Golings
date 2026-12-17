package swaparguments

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
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const shop = "testdata/shop"

// calls counts calls to money.Cents and money.Format outside package
// money, and reports whether package money still declares Cents.
func calls(t *testing.T) (cents, format int, declared bool) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.WalkDir(shop, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if file.Name.Name == "money" && n.Name.Name == "Cents" {
					declared = true
				}
			case *ast.SelectorExpr:
				if pkg, ok := n.X.(*ast.Ident); ok && pkg.Name == "money" {
					switch n.Sel.Name {
					case "Cents":
						cents++
					case "Format":
						format++
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return cents, format, declared
}

func TestNoCallsToCents(t *testing.T) {
	cents, format, declared := calls(t)
	if cents > 0 {
		t.Errorf("%d calls to money.Cents are left in %s, want 0", cents, shop)
	}
	if format != 36 {
		t.Errorf("%d calls to money.Format, want 36: one per former call to Cents", format)
	}
	if declared {
		t.Errorf("package money still declares Cents. Once nothing calls a deprecated function, delete it")
	}
}

func TestShopStillWorks(t *testing.T) {
	gotool.Run(t, shop, "vet", "./...")
	gotool.Run(t, shop, "test", "-count=1", "./...")
}
