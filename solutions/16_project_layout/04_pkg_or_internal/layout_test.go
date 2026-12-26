package pkgorinternal

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const (
	project    = "testdata/project"
	accounting = "testdata/accounting"
	billing    = "github.com/acme/billing"
)

func TestLayout(t *testing.T) {
	gotool.CheckLayout(t, project)
	if _, err := os.Stat(project + "/pkg"); err == nil {
		t.Errorf("pkg/ still exists, want each of its packages where it belongs")
	}
}

func TestAccounting(t *testing.T) {
	got := gotool.Run(t, accounting, "run", ".")
	if want := "invoice 2026-0042: 119000 cents until 2026-10-30\n"; got != want {
		t.Errorf("go run . in %s printed %q, want %q", accounting, got, want)
	}
}

func TestOnlyWhatAccountingNeedsIsPublic(t *testing.T) {
	imports := strings.Fields(gotool.Run(t, accounting, "list", "-f", `{{join .Imports "\n"}}`, "./..."))
	needed := func(path string) bool { return path == billing || strings.HasPrefix(path, billing+"/") }
	if !slices.ContainsFunc(imports, needed) {
		t.Errorf("accounting imports nothing from billing any more, so it does not notice when billing changes the message")
	}
	for rel, name := range gotool.Packages(t, project) {
		path := strings.TrimSuffix(billing+"/"+rel, "/.")
		if name == "main" || slices.Contains(imports, path) {
			continue
		}
		if _, err := gotool.ImportFrom(t, project, path); err == nil {
			t.Errorf("another module can import %s, and accounting does not need it, so billing cannot change it freely", path)
		}
	}
}

func TestRuns(t *testing.T) {
	gotool.Run(t, project, "vet", "./...")
	got := gotool.Run(t, project, "run", "./cmd/billing-api")
	want := "listening on :9090, invoices due in 30 days\n" + `{"number":"2026-0042","cents":119000,"due":"2026-10-30"}` + "\n"
	if got != want {
		t.Errorf("go run ./cmd/billing-api printed %q, want %q", got, want)
	}
}
