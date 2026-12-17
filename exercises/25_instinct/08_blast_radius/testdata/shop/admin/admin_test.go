package admin

import (
	"testing"

	"example.com/shop/catalog"
)

func TestDashboardWithProducts(t *testing.T) {
	_ = catalog.Product{SKU: "tea-001"}
	_ = Dashboard{}
}
