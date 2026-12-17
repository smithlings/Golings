package conversions

import "testing"

func TestLabel(t *testing.T) {
	if got := Label(8080); got != "port 8080" {
		t.Errorf("Label(8080) = %q, want %q: string(rune(n)) is the character with code n, not its digits; use strconv.Itoa", got, "port 8080")
	}
}

func TestParsePort(t *testing.T) {
	if n, err := ParsePort("443"); err != nil || n != 443 {
		t.Errorf(`ParsePort("443") = %d, %v; want 443, nil`, n, err)
	}
	if _, err := ParsePort("https"); err == nil {
		t.Errorf(`ParsePort("https") returned no error; want the strconv error`)
	}
}

func TestAverage(t *testing.T) {
	if got := Average(1, 2); got != 1.5 {
		t.Errorf("Average(1, 2) = %v, want 1.5: (a + b) / 2 on ints truncates before float64 sees it; convert before dividing", got)
	}
}
