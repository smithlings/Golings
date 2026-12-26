package tally

import "testing"

func TestTally(t *testing.T) {
	lines := []string{
		"INFO server started",
		"",
		"WARN disk 80% full",
		"ERROR payment declined",
		"INFO retrying",
		"FATAL out of memory",
		"EOF",
		"ERROR this line is after EOF",
	}
	errors, warnings, first := Tally(lines)
	if errors != 2 || warnings != 1 || first != 4 {
		t.Errorf("Tally = %d errors, %d warnings, first error on line %d; want 2, 1, 4", errors, warnings, first)
	}

	errors, warnings, first = Tally([]string{"INFO ok", "DEBUG noise"})
	if errors != 0 || warnings != 0 || first != -1 {
		t.Errorf("Tally of a clean log = %d, %d, %d; want 0, 0, -1", errors, warnings, first)
	}

	// The level is the whole first word, not the first few letters.
	lines = []string{"ERRORS are counted hourly", "WARNINGS are too", "FATALITY is a game term", "EOFS happen", "WARN disk 90% full"}
	errors, warnings, first = Tally(lines)
	if errors != 0 || warnings != 1 || first != -1 {
		t.Errorf("Tally(%q) = %d, %d, %d; want 0, 1, -1", lines, errors, warnings, first)
	}
}
