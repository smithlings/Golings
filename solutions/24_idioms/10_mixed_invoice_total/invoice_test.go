package invoice

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func testCatalog(t *testing.T) *Catalog {
	t.Helper()
	cat, err := ReadCatalog(strings.NewReader(catalogText))
	if err != nil {
		t.Fatalf("ReadCatalog: %v", err)
	}
	return cat
}

const catalogText = `# shop prices, in euros
MUG-01 12.00
TEE-M  19.99
PIN    2.5
SAMPLE 0
`

func TestBuild(t *testing.T) {
	cat := testCatalog(t)
	tests := []struct {
		order   string
		code    string
		want    int
		wantErr error
	}{
		{"MUG-01 1", "", 1428, nil},
		{"MUG-01 2\nPIN 4\n", "", 4046, nil},
		{"\nTEE-M 1\n\n  PIN 1  \n# gift wrap\n", "", 2676, nil},
		{"PIN 2\nPIN 3", "", 1488, nil},
		{"MUG-01 1\nSAMPLE 3", "welcome10", 1285, nil},
		{"MUG-01 10", "STAFF25", 10710, nil},
		{"", "", 0, ErrEmptyOrder},
		{"HAT 1", "", 0, ErrUnknownSKU},
		{"PIN 1\nHAT 2", "", 0, ErrUnknownSKU},
		{"PIN 0", "", 0, ErrBadQuantity},
		{"MUG-01 2\nPIN -3", "", 0, ErrBadQuantity},
		{"PIN many", "", 0, strconv.ErrSyntax},
		{"PIN 1", "WELCOM10", 0, ErrUnknownCode},
	}
	for _, tc := range tests {
		inv, err := Build("2026-001", "Ada", tc.order, cat, tc.code)
		if !errors.Is(err, tc.wantErr) {
			t.Errorf("Build(%q, code %q) error = %v, want one that errors.Is finds %v in", tc.order, tc.code, err, tc.wantErr)
			continue
		}
		if got := inv.Total(); got != tc.want {
			t.Errorf("Build(%q, code %q).Total() = %d, want %d", tc.order, tc.code, got, tc.want)
		}
	}
	if _, err := Build("2026-001", "Ada", "PIN", cat, ""); err == nil {
		t.Error(`Build("PIN") = nil error, want an error for the missing quantity`)
	}
}

func TestReadCatalog(t *testing.T) {
	cat := testCatalog(t)
	if got, want := cat.SKUs(), []string{"MUG-01", "PIN", "SAMPLE", "TEE-M"}; !slices.Equal(got, want) {
		t.Errorf("SKUs() = %q, want %q", got, want)
	}
	if got, ok := cat.Price("PIN"); !ok || got != 250 {
		t.Errorf("Price(%q) = %d, %t, want 250, true", "PIN", got, ok)
	}
	bad := []struct {
		text    string
		wantErr error
	}{
		{"MUG-01", nil},
		{"MUG-01 12,00", strconv.ErrSyntax},
		{"MUG-01 1.999", nil},
		{"MUG-01 -1", nil},
		{"MUG-01 -0.50", nil},
		{"MUG-01 1.-5", strconv.ErrSyntax},
		{"MUG-01 1.+5", strconv.ErrSyntax},
	}
	for _, tc := range bad {
		_, err := ReadCatalog(strings.NewReader(tc.text))
		if err == nil {
			t.Errorf("ReadCatalog(%q) = nil error, want an error", tc.text)
			continue
		}
		if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
			t.Errorf("ReadCatalog(%q) error = %v, want one that errors.Is finds %v in", tc.text, err, tc.wantErr)
		}
	}
}

func ExampleInvoice_Print() {
	var cat Catalog
	for sku, cents := range map[string]int{"MUG-01": 1200, "LAMP": 129900} {
		if err := cat.Set(sku, cents); err != nil {
			fmt.Println(err)
			return
		}
	}
	inv, err := Build("2026-042", "Grace", "MUG-01 2\nLAMP 1", &cat, "spring5")
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := inv.Print(os.Stdout); err != nil {
		fmt.Println(err)
	}
	// Output:
	// Invoice 2026-042 for Grace
	//
	//        MUG-01  2 x     12.00     24.00
	//          LAMP  1 x  1,299.00  1,299.00
	//      Subtotal                 1,323.00
	//   Discount 5%                   -66.15
	//       VAT 19%                   238.80
	//         Total                 1,495.65
}

// TestIdioms reads the package's .go files, not the tests, and reports the
// habits this chapter covers.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	pos := func(n ast.Node) string {
		p := fset.Position(n.Pos())
		return fmt.Sprintf("%s:%d", p.Filename, p.Line)
	}
	stutters := func(name, prefix string) bool {
		return prefix != "" && len(name) > len(prefix) && strings.EqualFold(name[:len(prefix)], prefix) && unicode.IsUpper(rune(name[len(prefix)]))
	}

	for _, file := range files {
		pkg := file.Name.Name
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() && strings.Contains(strings.ToLower(d.Name.Name), pkg) {
					t.Errorf("%s: callers write %s.%s, which says %s twice", pos(d), pkg, d.Name.Name, pkg)
				}
				if depth := ifDepth(d.Body); depth > 2 {
					t.Errorf("%s: %s nests if statements %d deep. The return for each failed check ends up far below the check, and a branch that returns nothing is easy to miss", pos(d), d.Name.Name, depth)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if ts.Name.IsExported() && stutters(ts.Name.Name, pkg) {
						t.Errorf("%s: callers write %s.%s, which says %s twice", pos(ts), pkg, ts.Name.Name, pkg)
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, f := range st.Fields.List {
						for _, name := range f.Names {
							if stutters(name.Name, ts.Name.Name) || stutters(name.Name, strings.TrimPrefix(strings.ToLower(ts.Name.Name), pkg)) {
								t.Errorf("%s: field %s repeats its type: callers write %s.%s", pos(name), name.Name, strings.ToLower(ts.Name.Name[:1]), name.Name)
							}
						}
					}
				}
			}
		}

		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ForStmt:
				if plainIndexLoop(n) {
					t.Errorf("%s: this loop counts 0 to len one step at a time by hand, so its start, bound and step are each a place for an off-by-one", pos(n))
				}
			case *ast.AssignStmt:
				// Only map lookups are checked. Some calls have a result
				// that is safe to drop, and that is for you to judge.
				if len(n.Lhs) != 2 || len(n.Rhs) != 1 {
					return true
				}
				_, lookup := n.Rhs[0].(*ast.IndexExpr)
				if id, ok := n.Lhs[1].(*ast.Ident); ok && lookup && id.Name == "_" {
					t.Errorf("%s: the ok from this map lookup is thrown away with _, so a key that is missing looks like one whose value is zero", pos(n))
				}
			case *ast.CallExpr:
				if !isCall(n, "errors", "New") && !isCall(n, "fmt", "Errorf") || len(n.Args) == 0 {
					return true
				}
				lit, ok := n.Args[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil || s == "" {
					return true
				}
				first, size := utf8.DecodeRuneInString(s)
				second, _ := utf8.DecodeRuneInString(s[size:])
				if unicode.IsUpper(first) && unicode.IsLower(second) {
					t.Errorf("%s: error string %q starts with a capital letter, but it will be read after a colon in a longer message", pos(lit), s)
				}
				if last, _ := utf8.DecodeLastRuneInString(s); strings.ContainsRune(".!?:\n", last) {
					t.Errorf("%s: error string %q ends with %q, so a wrapped message gets punctuation in the middle", pos(lit), s, last)
				}
				if strings.Contains(strings.ToLower(s), "failed to") {
					t.Errorf(`%s: error string %q says "failed to". Every layer that wraps it would say the same`, pos(lit), s)
				}
				if isCall(n, "fmt", "Errorf") && strings.Contains(s, "%v") && wrapsError(n.Args[1:]) {
					t.Errorf("%s: an error is formatted with %%v, which keeps its text but not the error, so errors.Is cannot find it", pos(lit))
				}
			}
			return true
		})
	}
}

// wrapsError reports whether any of args looks like an error value: a name
// starting with Err, or err.
func wrapsError(args []ast.Expr) bool {
	for _, a := range args {
		if id, ok := a.(*ast.Ident); ok && (id.Name == "err" || strings.HasPrefix(id.Name, "Err")) {
			return true
		}
	}
	return false
}

// ifDepth returns how deep if statements nest in n. An else if stays at the
// same level.
func ifDepth(n ast.Node) int {
	deepest := 0
	var walk func(n ast.Node, depth int)
	var visitIf func(ifs *ast.IfStmt, depth int)
	visitIf = func(ifs *ast.IfStmt, depth int) {
		deepest = max(deepest, depth+1)
		walk(ifs.Body, depth+1)
		switch e := ifs.Else.(type) {
		case *ast.IfStmt:
			visitIf(e, depth)
		case *ast.BlockStmt:
			walk(e, depth+1)
		}
	}
	walk = func(n ast.Node, depth int) {
		ast.Inspect(n, func(c ast.Node) bool {
			if ifs, ok := c.(*ast.IfStmt); ok {
				visitIf(ifs, depth)
				return false
			}
			return true
		})
	}
	walk(n, 0)
	return deepest
}

func isCall(call *ast.CallExpr, pkg, name string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// plainIndexLoop reports whether loop is the shape range replaces:
// for i := 0; i < len(x) (or len(x)-k); i++. Loops that step by more than
// one, count down or start elsewhere have a reason to manage their index.
func plainIndexLoop(loop *ast.ForStmt) bool {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Rhs) != 1 {
		return false
	}
	if lit, ok := init.Rhs[0].(*ast.BasicLit); !ok || lit.Value != "0" {
		return false
	}
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || (cond.Op != token.LSS && cond.Op != token.LEQ) {
		return false
	}
	bound := cond.Y
	if b, ok := bound.(*ast.BinaryExpr); ok && b.Op == token.SUB {
		bound = b.X
	}
	call, ok := bound.(*ast.CallExpr)
	if !ok {
		return false
	}
	if fn, ok := call.Fun.(*ast.Ident); !ok || fn.Name != "len" {
		return false
	}
	post, ok := loop.Post.(*ast.IncDecStmt)
	return ok && post.Tok == token.INC
}
