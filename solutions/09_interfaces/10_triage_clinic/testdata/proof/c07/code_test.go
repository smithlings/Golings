package c07

import (
	"slices"
	"testing"
)

func TestNothingMoves(t *testing.T) {
	calendar := []Entry{Appointment{"Ana", 540}, Break{600}, Appointment{"Tom", 615}}
	before := slices.Clone(calendar)
	Postpone(calendar, 20)
	if !slices.Equal(calendar, before) {
		t.Errorf("calendar = %v, want it unchanged", calendar)
	}
}
