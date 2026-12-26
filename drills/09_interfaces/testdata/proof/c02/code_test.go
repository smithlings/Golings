package c02

import "testing"

func TestZeroDegrees(t *testing.T) {
	lowest := map[string]int{"04-01": -3, "04-02": 0}
	for date, want := range map[string]string{
		"04-01": "-3 degrees",
		"04-02": "not measured", // wrong, it was 0 degrees
		"04-03": "not measured",
	} {
		if got := Night(lowest, date); got != want {
			t.Errorf("%s: %q, want %q", date, got, want)
		}
	}
}
