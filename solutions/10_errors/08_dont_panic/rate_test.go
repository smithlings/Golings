package rate

import "testing"

func TestParseRate(t *testing.T) {
	if n, err := ParseRate("250/s"); err != nil || n != 250 {
		t.Errorf(`ParseRate("250/s") = %d, %v; want 250, nil`, n, err)
	}
	for _, bad := range []string{"250", "250/min", "fast/s"} {
		if _, err := ParseRate(bad); err == nil {
			t.Errorf("ParseRate(%q) returned no error", bad)
		}
	}
}

func TestMustParseRate(t *testing.T) {
	if DefaultRate != 100 {
		t.Errorf("DefaultRate = %d, want 100", DefaultRate)
	}
	defer func() {
		if recover() == nil {
			t.Error(`MustParseRate("oops") did not panic`)
		}
	}()
	MustParseRate("oops")
}
