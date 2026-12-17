package ids

import "testing"

func TestNewIDGenerator(t *testing.T) {
	invoices := NewIDGenerator("inv")
	orders := NewIDGenerator("ord")
	for _, want := range []string{"inv-1", "inv-2", "inv-3"} {
		if got := invoices(); got != want {
			t.Errorf("invoices() = %q, want %q: the count starts over on every call", got, want)
		}
	}
	if got := orders(); got != "ord-1" {
		t.Errorf("orders() = %q, want %q: a new generator should start its own count at 1", got, "ord-1")
	}
}
