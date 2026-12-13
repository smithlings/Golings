package inventory

import (
	"testing"

	"github.com/smiduweorc/golings/internal/gotool"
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

func TestStockIsInternal(t *testing.T) {
	if _, err := gotool.ImportFrom(t, inventory, "github.com/acme/inventory/internal/stock"); err == nil {
		t.Errorf("another module could import internal/stock: is it under internal/?")
	}
}
