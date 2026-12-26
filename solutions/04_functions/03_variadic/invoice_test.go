package invoice

import "testing"

func TestTotal(t *testing.T) {
	if got := Total(); got != 0 {
		t.Errorf("Total() = %d, want 0", got)
	}
	if got := Total(250, 1999, 1); got != 2250 {
		t.Errorf("Total(250, 1999, 1) = %d, want 2250", got)
	}
}

func TestInvoiceTotal(t *testing.T) {
	if got := InvoiceTotal([]int{1200, 300, 45}); got != 1545 {
		t.Errorf("InvoiceTotal = %d, want 1545", got)
	}
}
