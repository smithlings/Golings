package mixedlayout

import (
	"os"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const project = "testdata/project"

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	pkgs := gotool.Packages(t, project)
	want := map[string]string{
		"cmd/shorty":     "main",
		"cmd/shortyd":    "main",
		"internal/code":  "code",
		"internal/store": "store",
	}
	for dir, name := range want {
		if pkgs[dir] != name {
			t.Errorf("want package %s in %s/, found %q", name, dir, pkgs[dir])
		}
	}
	if _, err := os.Stat(project + "/pkg"); err == nil {
		t.Errorf("pkg/ still exists, but this is an application, so its packages belong under internal/")
	}
}

func TestShorty(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	got := gotool.Run(t, project, "run", "./cmd/shorty", "https://go.dev", "https://pkg.go.dev")
	if want := "g8 https://go.dev\ng9 https://pkg.go.dev\n"; got != want {
		t.Errorf("go run ./cmd/shorty printed %q, want %q", got, want)
	}
	if out, err := gotool.Try(project, nil, "run", "./cmd/shorty", "ftp://example.com"); err == nil {
		t.Errorf("shorty accepted an ftp URL:\n%s", out)
	}
}
