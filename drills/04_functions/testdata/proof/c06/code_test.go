package c06

import "testing"

func TestWeekdayIsDoubled(t *testing.T) {
	weekday, weekend := SpotPrices(100)
	if weekday(30) != 6000 || weekend(30) != 6000 {
		t.Errorf("weekday %d, weekend %d, want 6000 for both", weekday(30), weekend(30))
	}
}
