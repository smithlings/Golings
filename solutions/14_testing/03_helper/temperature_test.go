package temperature

import "testing"

func assertTemp(t *testing.T, reading string, want float64) {
	t.Helper()
	got, err := ParseCelsius(reading)
	if err != nil || got != want {
		t.Errorf("ParseCelsius(%q) = %v, %v, want %v and nil", reading, got, err, want)
	}
}

func TestParseCelsius(t *testing.T) {
	assertTemp(t, "21.5C", 21.5)
	assertTemp(t, "-3C", -3)
	assertTemp(t, "0C", 0)
}
