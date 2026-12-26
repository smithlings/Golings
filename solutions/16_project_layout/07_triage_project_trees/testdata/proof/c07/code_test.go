package c07

import (
	"os"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

func TestEverybodyCanImportTheHelpers(t *testing.T) {
	const project = "testdata/project"
	trees.Check(t, "tree.txt", project)
	gotool.Run(t, project, "test", "./...")
	if out, err := gotool.ImportFrom(t, project, "example.org/money/moneytest"); err != nil {
		t.Errorf("another module cannot import moneytest:\n%s", out)
	}
}

func TestUnderInternalNobodyCan(t *testing.T) {
	project := t.TempDir()
	if err := os.CopyFS(project+"/internal", os.DirFS("testdata/project/moneytest")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(project+"/go.mod", []byte("module example.org/money\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	trees.Check(t, "internal.txt", project)
	if _, err := gotool.ImportFrom(t, project, "example.org/money/internal"); err == nil {
		t.Error("another module imported a package under internal/")
	}
}
