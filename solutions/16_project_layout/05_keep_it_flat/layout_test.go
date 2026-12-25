package keepitflat

import (
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const project = "testdata/project"

func TestFlat(t *testing.T) {
	gotool.CheckLayout(t, project)
	pkgs := gotool.Packages(t, project)
	if len(pkgs) != 1 || pkgs["."] != "semver" {
		t.Errorf("packages: %v, want exactly one, package semver at the root", slices.Sorted(maps.Keys(pkgs)))
	}
	if _, err := gotool.ImportFrom(t, project, "github.com/acme/semver"); err != nil {
		t.Errorf("another module cannot import github.com/acme/semver")
	}
	for _, name := range []string{"Comparer", "DefaultComparer"} {
		if _, err := gotool.Try(project, nil, "doc", "-u", ".", name); err == nil {
			t.Errorf("%s is still declared. Version can compare itself, so nothing needs it", name)
		}
	}
}

func TestStillWorks(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	if out := gotool.Run(t, project, "test", "-v", "./..."); !strings.Contains(out, "--- PASS: Test") {
		t.Errorf("no test ran in %s, want semver_test.go next to semver.go: it shows that the code still works after the move. go test -v printed:\n%s", project, out)
	}
}

func TestNoDirectoriesLeft(t *testing.T) {
	err := filepath.WalkDir(project, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || path == filepath.FromSlash(project) {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") {
			return fs.SkipDir // made by an editor or by git
		}
		dir, err := filepath.Rel(project, path)
		t.Errorf("%s still has the directory %s: delete it, even if it is empty", project, filepath.ToSlash(dir))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
