//go:build stage3

// Stage 3 of 3. Customers find names cut mid-word hard to read: "Desk lamp
// w...". When the cut falls inside a word, cut back to the end of the last
// whole word that fits, then add "...". The result may now be shorter than
// width. When not even the first word fits, cut mid-word as before.
//
// Reference: a few lines in one place, because the cut happens in one expression.

package stagedtruncate

import "testing"

func TestTruncateWholeWords(t *testing.T) {
	tests := []struct {
		name  string
		width int
		want  string
	}{
		{"Desk lamp with clamp", 14, "Desk lamp..."},
		{"Desk lamp with clamp", 13, "Desk lamp..."},
		{"Desk lamp with clamp", 12, "Desk lamp..."},
		{"Ergonomic office chair", 16, "Ergonomic..."},
		{"Crème brûlée tart", 10, "Crème..."},
		{"Supercalifragilistic", 10, "Superca..."},
	}
	for _, tc := range tests {
		if got := Truncate(tc.name, tc.width); got != tc.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tc.name, tc.width, got, tc.want)
		}
	}
}
