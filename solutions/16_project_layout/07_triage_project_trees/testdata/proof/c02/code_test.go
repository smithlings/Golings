package c02

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

const project = "testdata/project"

func TestABrokenPriceListStaysGreen(t *testing.T) {
	trees.Check(t, "tree.txt", project)
	out := gotool.Run(t, project, "test", "./...") // stops this test if a test fails
	if !strings.Contains(out, "example.org/shop/orders") || strings.Contains(out, "pricelist") {
		t.Errorf("want orders tested and no word about pricelist, got:\n%s", out)
	}
	if out, err := gotool.Try(project+"/pricelist", nil, "test", "./..."); err == nil || !strings.Contains(out, "want 300") {
		t.Errorf("the test of pricelist passes, want it to fail:\n%s", out)
	}
}
