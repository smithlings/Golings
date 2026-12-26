package c08

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

func TestBothBuildToday(t *testing.T) {
	for _, dir := range []string{"testdata/plain_before", "testdata/history_before"} {
		trees.Check(t, "tree.txt", dir)
		gotool.Run(t, dir, "build", "-o", t.TempDir(), "./...")
	}
}

func TestFineIfCustomersKnowsNoOrders(t *testing.T) {
	gotool.Run(t, "testdata/plain_after", "build", "-o", t.TempDir(), "./...")
}

func TestBrokenIfCustomersUsesOrder(t *testing.T) {
	if out, err := gotool.Try("testdata/history_after", nil, "build", "./..."); err == nil || !strings.Contains(out, "import cycle not allowed") {
		t.Errorf("go build says %v, want an import cycle:\n%s", err, out)
	}
}
