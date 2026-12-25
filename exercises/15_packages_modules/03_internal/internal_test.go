package internal

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const shop = "testdata/shop"

func TestShopStillWorks(t *testing.T) {
	gotool.Run(t, shop, "build", "./...")
	if out := gotool.Run(t, shop, "run", "./cmd/shop"); strings.TrimSpace(out) != "36.00" {
		t.Errorf("go run ./cmd/shop printed %q, want 36.00", out)
	}
}

func TestOthersCanUsePricing(t *testing.T) {
	if out, err := gotool.ImportFrom(t, shop, "example.com/shop/pricing"); err != nil {
		t.Fatalf("another team imports example.com/shop/pricing for Format, and its build is now broken:\n%s", out)
	}
	found := false
	for line := range strings.Lines(gotool.Run(t, shop, "doc", "-short", "./pricing")) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "func Format(") {
			found = true
		} else if line != "" {
			t.Errorf("another team can still use %q from pricing, want only Format there", line)
		}
	}
	if !found {
		t.Errorf("pricing has no Format, and other teams call it")
	}
}

func TestOutsidersAreRefused(t *testing.T) {
	private := 0
	for dir, name := range gotool.Packages(t, shop) {
		if dir == "pricing" || name == "main" {
			continue // pricing is public, and nobody can import a command
		}
		if dir != "internal" && !strings.HasPrefix(dir, "internal/") {
			t.Errorf("another module can import example.com/shop/%s, want pricing to be the only public package", dir)
			continue
		}
		private++
		out, err := gotool.ImportFrom(t, shop, "example.com/shop/"+dir)
		if err == nil {
			t.Errorf("another module can import example.com/shop/%s", dir)
		} else if !strings.Contains(out, "internal package") {
			t.Errorf("the outside build failed, but not because of internal/:\n%s", out)
		}
	}
	if private == 0 {
		t.Errorf("testdata/shop has no package under internal/ yet, want the discount code in one")
	}
}
