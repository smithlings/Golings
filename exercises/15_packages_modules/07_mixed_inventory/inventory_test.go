package inventory

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const inventory = "testdata/inventory"

func TestInventory(t *testing.T) {
	gotool.Run(t, inventory, "vet", "./...")
	got := gotool.Run(t, inventory, "run", "./cmd/inventory", "pear", "apple", "fig", "apple", "pear", "apple")
	want := "apple 3\nfig 1\npear 2\n"
	if got != want {
		t.Errorf("go run ./cmd/inventory printed\n%s\nwant (sorted by item)\n%s", got, want)
	}
}

func TestModulePath(t *testing.T) {
	if got := strings.TrimSpace(gotool.Run(t, inventory, "list", "-m")); got != "github.com/acme/inventory" {
		t.Errorf("module path = %q, want github.com/acme/inventory", got)
	}
}

func TestStockIsInternal(t *testing.T) {
	pkgs := gotool.Packages(t, inventory)
	if _, ok := pkgs["internal/stock"]; !ok {
		t.Errorf("there is no internal/stock package")
	}
	for rel, name := range pkgs {
		if name != "main" && !strings.HasPrefix(rel, "internal/") {
			t.Errorf("%s is a package another module can import", rel)
		}
	}
	if _, err := gotool.ImportFrom(t, inventory, "github.com/acme/inventory/internal/stock"); err == nil {
		t.Errorf("another module could import internal/stock: is it under internal/?")
	}
}
