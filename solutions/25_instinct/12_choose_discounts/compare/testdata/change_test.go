package discount

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import "testing"

func TestTotalChanged(t *testing.T) {
	tests := []struct {
		name string
		o    Order
		want int
	}{
		{"no discount", Order{UnitCents: 1000, Qty: 2}, 2000},
		{"bulk alone", Order{UnitCents: 1000, Qty: 10}, 9000},
		{"loyal alone", Order{UnitCents: 1000, Qty: 2, Loyal: true}, 1900},
		{"coupon alone", Order{UnitCents: 1000, Qty: 2, Coupon: "WELCOME5"}, 1500},
		{"unknown coupon", Order{UnitCents: 1000, Qty: 2, Coupon: "OTHER"}, 2000},
		{"bulk beats coupon", Order{UnitCents: 1000, Qty: 10, Coupon: "WELCOME5"}, 9000},
		{"coupon beats bulk", Order{UnitCents: 300, Qty: 10, Coupon: "WELCOME5"}, 2500},
		{"loyal on top of bulk", Order{UnitCents: 1000, Qty: 10, Loyal: true}, 8500},
		{"loyal on top of the larger", Order{UnitCents: 1000, Qty: 10, Loyal: true, Coupon: "WELCOME5"}, 8500},
		{"capped coupon", Order{UnitCents: 1000, Qty: 1, Coupon: "WELCOME5"}, 700},
		{"capped coupon and loyal", Order{UnitCents: 1000, Qty: 1, Loyal: true, Coupon: "WELCOME5"}, 700},
		{"below the cap", Order{UnitCents: 5000, Qty: 10, Loyal: true, Coupon: "WELCOME5"}, 42500},
		{"empty order", Order{Coupon: "WELCOME5"}, 0},
	}
	for _, tt := range tests {
		if got := Total(tt.o); got != tt.want {
			t.Errorf("%s: Total(%+v) = %d, want %d", tt.name, tt.o, got, tt.want)
		}
	}
}
