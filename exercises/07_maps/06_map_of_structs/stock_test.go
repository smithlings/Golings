package stock

import (
	"maps"
	"testing"
)

func shelf() map[string]Item {
	return map[string]Item{
		"PEN-01": {Name: "Gel pen", Qty: 10, PriceCents: 199},
		"INK-02": {Name: "Ink", Qty: 3, PriceCents: 850},
		"PAD-03": {Name: "Notepad", Qty: 5, PriceCents: 420},
	}
}

func TestSell(t *testing.T) {
	stock := shelf()
	order := []Line{{"PEN-01", 3}, {"INK-02", 3}, {"PEN-01", 2}}
	if err := Sell(stock, order); err != nil {
		t.Fatalf("Sell(%v) = %v, want nil: there is enough of everything", order, err)
	}
	want := map[string]Item{
		"PEN-01": {Name: "Gel pen", Qty: 5, PriceCents: 199},
		"INK-02": {Name: "Ink", Qty: 0, PriceCents: 850},
		"PAD-03": {Name: "Notepad", Qty: 5, PriceCents: 420},
	}
	if !maps.Equal(stock, want) {
		t.Errorf("after Sell(%v) the stock is\n\t%+v\nwant\n\t%+v", order, stock, want)
	}
}

func TestSellAllOrNothing(t *testing.T) {
	for _, tt := range []struct {
		name  string
		order []Line
	}{
		{"the second line asks for more than there is", []Line{{"PEN-01", 4}, {"INK-02", 4}}},
		{"the last SKU is unknown", []Line{{"PEN-01", 4}, {"INK-02", 1}, {"CAP-09", 1}}},
		{"a line for 0", []Line{{"PEN-01", 4}, {"INK-02", 0}}},
		{"a line for -2", []Line{{"PEN-01", 4}, {"INK-02", -2}}},
		{"two lines that are too much together", []Line{{"PEN-01", 6}, {"PEN-01", 6}}},
	} {
		stock := shelf()
		if err := Sell(stock, tt.order); err == nil {
			t.Errorf("%s: Sell(%v) = nil, want an error", tt.name, tt.order)
		}
		if want := shelf(); !maps.Equal(stock, want) {
			t.Errorf("%s: Sell(%v) left the stock at\n\t%+v\nwant it unchanged:\n\t%+v", tt.name, tt.order, stock, want)
		}
	}
}
