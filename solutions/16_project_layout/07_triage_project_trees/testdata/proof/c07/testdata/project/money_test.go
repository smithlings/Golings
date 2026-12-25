package money

import (
	"testing"

	"example.org/money/moneytest"
)

func TestRoundTrip(t *testing.T) {
	for _, cents := range moneytest.Amounts(50) {
		if got, err := Parse(Format(cents)); got != cents || err != nil {
			t.Errorf("%d comes back as %d, %v", cents, got, err)
		}
	}
}
