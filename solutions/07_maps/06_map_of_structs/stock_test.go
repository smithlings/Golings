package stock

import "testing"

func TestSell(t *testing.T) {
	stock := map[string]Item{"PEN-01": {Name: "Gel pen", Qty: 10, PriceCents: 199}}
	if err := Sell(stock, "PEN-01", 3); err != nil {
		t.Fatalf("Sell = %v", err)
	}
	if got := stock["PEN-01"].Qty; got != 7 {
		t.Errorf("Qty = %d after selling 3 of 10, want 7", got)
	}
	if err := Sell(stock, "PEN-01", 8); err == nil {
		t.Errorf("selling 8 of 7 should fail")
	}
	if err := Sell(stock, "INK-02", 1); err == nil {
		t.Errorf("selling an unknown SKU should fail")
	}
}
