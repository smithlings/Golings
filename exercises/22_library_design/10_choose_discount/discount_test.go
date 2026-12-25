package discount

import "testing"

func TestTotal(t *testing.T) {
	tests := []struct {
		name string
		cart Cart
		want int
	}{
		{"no discount", Cart{Unit: 500, Qty: 6}, 3000},
		{"percent", Cart{500, 6, []Discount{Percent(10)}}, 2700},
		{"percent rounds down", Cart{333, 1, []Discount{Percent(10)}}, 300},
		{"fixed", Cart{500, 6, []Discount{Fixed(250)}}, 2750},
		{"buy 2 get 1", Cart{500, 7, []Discount{BuyGet(3)}}, 2500},
		{"buy 0 get 1", Cart{500, 7, []Discount{BuyGet(0)}}, 3500},
		{"buy -1 get 1", Cart{500, 7, []Discount{BuyGet(-1)}}, 3500},
		{"two together", Cart{500, 6, []Discount{Percent(10), BuyGet(3)}}, 1700},
		{"fixed above price", Cart{500, 1, []Discount{Fixed(900)}}, 0},
	}
	for _, tt := range tests {
		if got := tt.cart.Total(); got != tt.want {
			t.Errorf("%s: Total() = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestTotalNeverNegative(t *testing.T) {
	cart := Cart{Unit: 1000, Qty: 2, Discounts: []Discount{Percent(60), Fixed(1000)}}
	if got := cart.Total(); got != 0 {
		t.Errorf("Total() = %d, want 0: the two discounts together take off 2200 of 2000", got)
	}
}
