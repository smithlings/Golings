package donewhen

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const test = `package p
import "testing"
func TestX(t *testing.T) { _ = Add(1); _ = ErrGone; var _ Thing }
`

func TestCheck(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		found   bool
		missing []string
	}{
		{"names all", "// Done when: Add, ErrGone and Thing work.\npackage p\nfunc Add(int) int { return 0 }\nvar ErrGone error\ntype Thing struct{}\n", true, nil},
		{"leaves some out", "// Done when: Add works.\npackage p\nfunc Add(int) int { return 0 }\nvar ErrGone error\ntype Thing struct{}\n", true, []string{"ErrGone", "Thing"}},
		{"word boundary", "// Done when: Adder works, ErrGone and Thing too.\npackage p\nfunc Add(int) int { return 0 }\nvar ErrGone error\ntype Thing struct{}\n", true, []string{"Add"}},
		{"no line", "package p\nfunc Add(int) int { return 0 }\nvar ErrGone error\ntype Thing struct{}\n", false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := Check(write(t, map[string]string{"p.go": c.src, "p_test.go": test}))
			if err != nil {
				t.Fatal(err)
			}
			if r.Found != c.found || !slices.Equal(r.Missing, c.missing) {
				t.Errorf("Check = %+v, want Found %v Missing %v", r, c.found, c.missing)
			}
		})
	}
}
