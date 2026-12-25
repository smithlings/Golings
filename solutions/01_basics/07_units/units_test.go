package units

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

// compile checks the files of this package together with a few more lines, and
// returns what the compiler would say.
func compile(t *testing.T, more string) error {
	t.Helper()
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	extra, err := parser.ParseFile(fset, "more.go", "package units\n"+more, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	_, err = conf.Check("units", fset, append(files, extra), nil)
	return err
}

func TestSizes(t *testing.T) {
	if KiB != 1024 || MiB != 1024*1024 || GiB != 1024*1024*1024 {
		t.Errorf("KiB, MiB, GiB = %d, %d, %d; want 1024, 1048576, 1073741824", int64(KiB), int64(MiB), int64(GiB))
	}
	for _, line := range []string{
		"var cache int64 = 2 * MiB",
		"var header uint32 = 3 * KiB",
		"var half float64 = 0.5 * GiB",
	} {
		if err := compile(t, line); err != nil {
			t.Errorf("another file of this package has the line\n\t%s\nand the compiler says: %v", line, err)
		}
	}
}

func TestParts(t *testing.T) {
	const part = 8 * 1024 * 1024
	for _, tt := range []struct{ size, want int64 }{
		{0, 0}, {1, 1}, {part, 1}, {part + 1, 2}, {10 * part, 10},
	} {
		if got := Parts(tt.size); got != tt.want {
			t.Errorf("Parts(%d) = %d, want %d", tt.size, got, tt.want)
		}
	}
}

func TestExpired(t *testing.T) {
	for _, tt := range []struct {
		age  Hours
		want bool
	}{
		{0, false}, {31, false}, {30 * 24, false}, {30*24 + 1, true},
	} {
		if got := Expired(tt.age); got != tt.want {
			t.Errorf("Expired(%d) = %t, want %t: a backup of %d hours is %d days old, and we keep %d days",
				tt.age, got, tt.want, tt.age, tt.age/24, Keep)
		}
	}
	if err := compile(t, "func ask(age Days) bool { return Expired(age) }"); err == nil {
		t.Error("the compiler accepts Days where Expired wants Hours")
	}
	if err := compile(t, "var _ Days = Keep"); err != nil {
		t.Errorf("Keep should be a number of Days, and the compiler says: %v", err)
	}
	if err := compile(t, "var _ Hours = Keep"); err == nil {
		t.Error("the compiler accepts Keep where Hours are wanted, so nobody notices when the two are mixed up")
	}
}

// Keep has to stand somewhere besides its own line.
func TestExpiredFollowsKeep(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == "Keep" {
				found++
			}
			return true
		})
	}
	if found < 2 {
		t.Error("nothing uses Keep. If somebody changes it to 60 days, Expired does not know")
	}
}
