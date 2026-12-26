package main

import (
	"slices"
	"testing"
)

func TestParseCents(t *testing.T) {
	for in, want := range map[string]Cents{"90": 9000, "12.5": 1250, "12.50": 1250, "0.05": 5, "10000": 1000000} {
		if got, err := ParseCents(in); err != nil || got != want {
			t.Errorf("ParseCents(%q) = %d, %v, want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "0", "-1", "1.", "1.234", "1e3", "10000.01"} {
		if got, err := ParseCents(in); err == nil {
			t.Errorf("ParseCents(%q) = %d, want an error", in, got)
		}
	}
}

func TestSettle(t *testing.T) {
	trip := &Trip{Friends: []string{"Ana", "Ben", "Zoë"}, Expenses: []Expense{{"Ana", 9000, "boat"}, {"Ben", 1250, "bread"}}}
	want := []Payment{{"Zoë", "Ana", 3416}, {"Ben", "Ana", 2167}}
	if got := trip.Settle(); !slices.Equal(got, want) {
		t.Errorf("Settle() = %v, want %v", got, want)
	}
}
