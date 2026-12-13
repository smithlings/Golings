package pkgorinternal

import (
	"os"
	"testing"

	"github.com/smiduweorc/golings/internal/gotool"
)

const project = "testdata/project"

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	if _, err := os.Stat(project + "/pkg"); err == nil {
		t.Errorf("pkg/ still exists: an application keeps its packages in internal/")
	}
	if _, err := gotool.ImportFrom(t, project, "github.com/acme/billing/internal/invoices"); err == nil {
		t.Errorf("another module imported internal/invoices: is it under internal/?")
	}
}

func TestRuns(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	got := gotool.Run(t, project, "run", "./cmd/billing-api")
	if want := "listening on :9090, invoices due in 30 days\n"; got != want {
		t.Errorf("go run ./cmd/billing-api printed %q, want %q", got, want)
	}
}
