package c01

import (
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

const project = "testdata/project"

func TestOneCommandInstallsIt(t *testing.T) {
	trees.Check(t, "tree.txt", project)
	gotool.Run(t, project, "vet", "./...")
	gotool.Run(t, project, "test", "./...")
	gotool.Run(t, project, "build", "-o", t.TempDir(), ".")
	if got := gotool.Run(t, project, "run", "."); got != "Ada: 45.00\n" {
		t.Errorf("the program prints %q", got)
	}
}

func TestNobodyCanImportIt(t *testing.T) {
	if _, err := gotool.ImportFrom(t, project, "example.org/bikes"); err == nil {
		t.Error("another module imported package main")
	}
}
