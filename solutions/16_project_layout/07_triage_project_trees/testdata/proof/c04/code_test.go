package c04

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

func TestTheChangeMakesACircle(t *testing.T) {
	trees.Check(t, "tree.txt", "testdata/before")
	trees.Check(t, "tree.txt", "testdata/after")
	gotool.Run(t, "testdata/before", "build", "-o", t.TempDir(), "./...")
	if out, err := gotool.Try("testdata/after", nil, "build", "./..."); err == nil || !strings.Contains(out, "import cycle not allowed") {
		t.Errorf("go build says %v, want an import cycle:\n%s", err, out)
	}
}
