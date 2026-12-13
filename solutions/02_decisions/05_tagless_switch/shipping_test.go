package shipping

import "testing"

func TestTier(t *testing.T) {
	cases := []struct {
		kg   float64
		want string
	}{
		{-1, "invalid"},
		{0, "invalid"},
		{0.2, "letter"},
		{0.5, "letter"},
		{0.6, "parcel"},
		{20, "parcel"},
		{20.1, "freight"},
	}
	for _, c := range cases {
		if got := Tier(c.kg); got != c.want {
			t.Errorf("Tier(%v) = %q, want %q", c.kg, got, c.want)
		}
	}
}
