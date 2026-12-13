package grabbag

import (
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const project = "testdata/project"

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	pkgs := gotool.Packages(t, project)
	for _, dir := range []string{"internal/slug", "internal/readtime"} {
		if _, ok := pkgs[dir]; !ok {
			t.Errorf("no package in %s/ yet", dir)
		}
	}
}

func TestRuns(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	got := gotool.Run(t, project, "run", ".")
	if want := "/posts/why-go-has-no-src-folder (1 min read)\n"; got != want {
		t.Errorf("go run . printed %q, want %q", got, want)
	}
}
