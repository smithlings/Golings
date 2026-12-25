package c10

import "testing"

func TestBadInputLooksLikeZero(t *testing.T) {
	for _, field := range []string{"2x", "two", ""} {
		if got := Quantity(field); got != 0 {
			t.Errorf("Quantity(%q) = %d", field, got)
		}
	}
	if got := Quantity("99999999999999999999"); got != 1<<63-1 {
		t.Errorf("too large gives %d", got)
	}
}
