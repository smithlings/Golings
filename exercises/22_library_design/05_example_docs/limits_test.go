package money

import (
	"math"
	"testing"
)

// The smallest int64 has no positive counterpart, so code that parses or
// prints the magnitude and then applies the sign overflows on it.
func TestSmallestAmount(t *testing.T) {
	m, err := Parse("-92233720368547758.08 EUR")
	if err != nil {
		t.Fatalf("Parse of the smallest amount: %v", err)
	}
	if m.Cents != math.MinInt64 {
		t.Fatalf("Cents = %d, want %d", m.Cents, int64(math.MinInt64))
	}
	if got, want := m.String(), "EUR -92233720368547758.08"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
