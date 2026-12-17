package ids

import "testing"

func TestNewIDGenerator(t *testing.T) {
	invoices := NewIDGenerator("inv")
	orders := NewIDGenerator("ord")
	for _, want := range []string{"inv-1", "inv-2", "inv-3"} {
		if got := invoices(); got != want {
			t.Errorf("invoices() = %q, want %q: a variable declared inside the literal is fresh on every call", got, want)
		}
	}
	if got := orders(); got != "ord-1" {
		t.Errorf("orders() = %q, want %q: each call to NewIDGenerator declares a new variable, so each generator has its own counter", got, "ord-1")
	}
}
