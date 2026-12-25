package orders

import "testing"

func TestString(t *testing.T) {
	tests := []struct {
		s    Status
		want string
	}{
		{Pending, "pending"},
		{Paid, "paid"},
		{Shipped, "shipped"},
		{Delivered, "delivered"},
		{Status(7), "unknown"},
		{Status(-1), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("Status(%d).String() = %q, want %q", int(tt.s), got, tt.want)
		}
	}
}

func TestCanCancel(t *testing.T) {
	tests := []struct {
		s    Status
		want bool
	}{
		{Pending, true},
		{Paid, true},
		{Shipped, false},
		{Delivered, false},
		{Status(7), false},
		{Status(-1), false},
	}
	for _, tt := range tests {
		if got := tt.s.CanCancel(); got != tt.want {
			t.Errorf("%v.CanCancel() = %v, want %v", tt.s, got, tt.want)
		}
	}
}
