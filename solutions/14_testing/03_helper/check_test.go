//go:build !mutant

package temperature

// This file grades your tests. You can read it, but don't edit it.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestCheckHelperReportsCaller(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "temperature_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var first, last int
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "assertTemp" {
			first, last = fset.Position(fn.Pos()).Line, fset.Position(fn.End()).Line
		}
	}
	if first == 0 {
		t.Fatal("temperature_test.go has no assertTemp function: keep the helper")
	}

	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-tags", "mutant", "-run", "^TestParseCelsius$", ".")
	out, _ := cmd.CombinedOutput()
	lines := regexp.MustCompile(`temperature_test\.go:(\d+):`).FindAllStringSubmatch(string(out), -1)
	if len(lines) == 0 {
		t.Fatalf("no failures against the broken ParseCelsius. Keep the assertTemp calls:\n%s", out)
	}
	for _, m := range lines {
		if n, _ := strconv.Atoi(m[1]); n >= first && n <= last {
			t.Errorf("a failure is reported at temperature_test.go:%d, inside assertTemp, so you can't tell which call failed. Mark the helper.", n)
			break
		}
	}
	if t.Failed() {
		t.Logf("output against the broken ParseCelsius:\n%s", strings.TrimSpace(string(out)))
	}
}
