package internal

import (
	"os"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const shop = "testdata/shop"

func TestShopBuilds(t *testing.T) {
	if _, err := os.Stat(shop + "/pricing"); err == nil {
		t.Errorf("testdata/shop/pricing/ still exists, want pricing only under internal/")
	}
	gotool.Run(t, shop, "build", "./...")
	if out := gotool.Run(t, shop, "run", "./cmd/shop"); strings.TrimSpace(out) != "3600" {
		t.Errorf("go run ./cmd/shop printed %q, want 3600", out)
	}
}

func TestOutsidersAreRefused(t *testing.T) {
	if _, err := os.Stat(shop + "/internal/pricing"); err != nil {
		t.Fatalf("testdata/shop/internal/pricing/ does not exist yet")
	}
	out, err := gotool.ImportFrom(t, shop, "example.com/shop/internal/pricing")
	if err == nil {
		t.Fatalf("another module imported example.com/shop/internal/pricing: is pricing under internal/?")
	}
	if !strings.Contains(out, "internal package") {
		t.Errorf("the outside build failed, but not because of internal/:\n%s", out)
	}
}
