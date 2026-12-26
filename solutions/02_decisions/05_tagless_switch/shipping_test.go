package shipping

import "testing"

func TestTier(t *testing.T) {
	cases := []struct {
		kg, cm float64
		want   string
		why    string
	}{
		{0.2, 20, "letter", "light and short"},
		{0.5, 35, "letter", "both limits are included"},
		{0.6, 20, "parcel", "too heavy for a letter"},
		{0.2, 36, "parcel", "too long for a letter"},
		{20, 120, "parcel", "both limits are included"},
		{5, 121, "bulky", "longer than 120 cm"},
		{0.2, 150, "bulky", "a poster tube: light, and still too long"},
		{5, 120.5, "bulky", "half a centimetre over the limit"},
		{20.1, 50, "freight", "heavier than 20 kg"},
		{20.05, 50, "freight", "50 grams over the limit"},
		{30, 20, "freight", "heavier than 20 kg, and short"},
		{30, 200, "freight", "heavy and long: the weight decides"},
		{0, 20, "invalid", "no weight"},
		{-1, 200, "invalid", "a negative weight, whatever the length is"},
		{0.2, 0, "invalid", "no length"},
		{30, -5, "invalid", "a negative length, whatever the weight is"},
	}
	for _, c := range cases {
		if got := Tier(c.kg, c.cm); got != c.want {
			t.Errorf("Tier(%v kg, %v cm) = %q, want %q (%s)", c.kg, c.cm, got, c.want, c.why)
		}
	}
}
