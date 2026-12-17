package discount

import "testing"

func TestTotal(t *testing.T) {
	tests := []struct {
		name string
		o    Order
		want int
	}{
		{"no discount", Order{UnitCents: 1000, Qty: 1}, 1000},
		{"nine is not bulk", Order{UnitCents: 1000, Qty: 9}, 9000},
		{"ten is bulk", Order{UnitCents: 1000, Qty: 10}, 9000},
		{"more than ten", Order{UnitCents: 1000, Qty: 20}, 18000},
		{"loyal", Order{UnitCents: 1000, Qty: 2, Loyal: true}, 1900},
		{"coupon", Order{UnitCents: 1000, Qty: 2, Coupon: "WELCOME5"}, 1500},
		{"unknown coupon", Order{UnitCents: 1000, Qty: 2, Coupon: "OTHER"}, 2000},
		{"bulk and loyal", Order{UnitCents: 1000, Qty: 10, Loyal: true}, 8500},
		{"loyal and coupon", Order{UnitCents: 1000, Qty: 2, Loyal: true, Coupon: "WELCOME5"}, 1400},
		{"all three", Order{UnitCents: 2000, Qty: 10, Loyal: true, Coupon: "WELCOME5"}, 16500},
		{"never below zero", Order{UnitCents: 100, Qty: 1, Coupon: "WELCOME5"}, 0},
	}
	for _, tt := range tests {
		if got := Total(tt.o); got != tt.want {
			t.Errorf("%s: Total(%+v) = %d, want %d", tt.name, tt.o, got, tt.want)
		}
	}
}
