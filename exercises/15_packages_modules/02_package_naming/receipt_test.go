package receipt

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLine(t *testing.T) {
	got, err := Line("espresso", "2.50")
	if err != nil || got != "espresso €2.50" {
		t.Errorf(`Line("espresso", "2.50") = %q, %v, want "espresso €2.50" and nil`, got, err)
	}
}

func TestPackageName(t *testing.T) {
	if _, err := os.Stat("utils"); err == nil {
		t.Errorf("the utils/ directory still exists: name the package for what it provides (money)")
	}
	names, _ := filepath.Glob("money/*.go")
	if len(names) == 0 {
		t.Fatalf("no money/ package yet")
	}
	fset := token.NewFileSet()
	for _, name := range names {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		if file.Name.Name != "money" {
			t.Errorf("%s: package clause is %q, want money", name, file.Name.Name)
		}
		for _, decl := range file.Scope.Objects {
			if strings.Contains(strings.ToLower(decl.Name), "money") {
				t.Errorf("%s stutters: callers would write money.%s", decl.Name, decl.Name)
			}
		}
	}
}
