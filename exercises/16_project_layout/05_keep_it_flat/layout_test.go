package keepitflat

import (
	"maps"
	"slices"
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
}

func TestStillWorks(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	gotool.Run(t, project, "test", "./...")
}
