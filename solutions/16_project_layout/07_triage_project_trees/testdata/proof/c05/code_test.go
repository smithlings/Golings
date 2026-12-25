package c05

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

func TestTheFolderDoesNotCount(t *testing.T) {
	trees.Check(t, "tree.txt", "testdata/project")
	gotool.Run(t, "testdata/project", "build", "-o", t.TempDir(), "./...")
	out, err := gotool.Try("testdata/project/labels", nil, "build", "./...")
	if err == nil || !strings.Contains(out, "use of internal package example.org/shop/internal/barcode not allowed") {
		t.Errorf("go build says %v, want the import refused:\n%s", err, out)
	}
}
