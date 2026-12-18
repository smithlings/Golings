package pkgorinternal

import (
	"os"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const project = "testdata/project"

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	if _, err := os.Stat(project + "/pkg"); err == nil {
		t.Errorf("pkg/ still exists: an application keeps its packages in internal/")
	}
	pkgs := gotool.Packages(t, project)
	if _, ok := pkgs["internal/invoices"]; !ok {
		t.Errorf("there is no internal/invoices package: the billing code belongs under internal/")
	}
	for rel, name := range pkgs {
		if name != "main" && !strings.HasPrefix(rel, "internal/") {
			t.Errorf("%s is a package another module can import: an application keeps its packages in internal/", rel)
		}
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
