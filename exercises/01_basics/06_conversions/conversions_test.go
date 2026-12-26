package conversions

import "testing"

func TestLabel(t *testing.T) {
	if got := Label(8080); got != "port 8080" {
		t.Errorf("Label(8080) = %q, want %q: string(rune(n)) is the character with code n, not its digits", got, "port 8080")
	}
	if got := Label(443); got != "port 443" {
		t.Errorf("Label(443) = %q, want %q", got, "port 443")
	}
}

func TestParsePort(t *testing.T) {
	if n, err := ParsePort("443"); err != nil || n != 443 {
		t.Errorf(`ParsePort("443") = %d, %v; want 443, nil`, n, err)
	}
	if n, err := ParsePort("0"); err != nil || n != 0 {
		t.Errorf(`ParsePort("0") = %d, %v; want 0, nil: 0 is a number too, so only the error can say that a parse failed`, n, err)
	}
	if n, err := ParsePort("99999999999999999999"); err == nil {
		t.Errorf(`ParsePort("99999999999999999999") = %d and no error; want the strconv error, because the number does not fit in an int`, n)
	}
	if _, err := ParsePort("https"); err == nil {
		t.Errorf(`ParsePort("https") returned no error; want the strconv error`)
	}
}

func TestAverage(t *testing.T) {
	if got := Average(1, 2); got != 1.5 {
		t.Errorf("Average(1, 2) = %v, want 1.5: (a + b) / 2 on ints truncates before float64 sees it", got)
	}
	if got := Average(2, 5); got != 3.5 {
		t.Errorf("Average(2, 5) = %v, want 3.5", got)
	}
}

func TestToWire(t *testing.T) {
	for _, port := range []int{0, 1, 443, 65535} {
		if got, err := ToWire(port); err != nil || int(got) != port {
			t.Errorf("ToWire(%d) = %d, %v, want %d and no error", port, got, err, port)
		}
	}
	for _, port := range []int{65536, 70000, -1} {
		if got, err := ToWire(port); err == nil || got != 0 {
			t.Errorf("ToWire(%d) = %d, %v, want 0 and an error: %d does not fit in a uint16", port, got, err, port)
		}
	}
}
