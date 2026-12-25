package c03

import (
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

const project = "testdata/project"

func TestBothGroupsAreServed(t *testing.T) {
	trees.Check(t, "tree.txt", project)
	gotool.Run(t, project, "vet", "./...")
	if out, err := gotool.ImportFrom(t, project, "example.org/roman"); err != nil {
		t.Errorf("programs that import example.org/roman no longer build:\n%s", out)
	}
	if got := gotool.Run(t, project, "run", "./cmd/roman", "-n", "14"); got != "XIV\n" {
		t.Errorf("the command prints %q", got)
	}
}
