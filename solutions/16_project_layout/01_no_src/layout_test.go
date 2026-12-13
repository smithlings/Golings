package nosrc

import (
	"testing"

	"github.com/smiduweorc/golings/internal/gotool"
)

const project = "testdata/project"

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	if gotool.Packages(t, project)["."] != "main" {
		t.Errorf("no main package at the project root: a single small command lives there")
	}
}

func TestRuns(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	got := gotool.Run(t, project, "run", ".")
	if want := "renew passport\nbook dentist\n"; got != want {
		t.Errorf("go run . printed %q, want %q", got, want)
	}
}
