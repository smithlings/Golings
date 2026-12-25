package c07

import "testing"

func TestParseOrderRejectsZero(t *testing.T) {
	for _, line := range []string{"0 rye", "0 baguette"} {
		if _, err := ParseOrder(line); err == nil {
			t.Errorf("ParseOrder(%q) gave no error", line)
		}
	}
}
