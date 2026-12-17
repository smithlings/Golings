//go:build stage2

// Stage 2 of 3. The shop now sells in France and Japan. A column of width 10
// holds 10 characters, however many bytes each one takes in UTF-8, and a cut
// must never split a character. (On a terminal some characters are two
// columns wide. This exercise counts characters, not columns.)
//
// Reference: nothing, because its stage 1 already treated the name as runes.

package stagedtruncate

import "testing"

func TestTruncateMultiByte(t *testing.T) {
	tests := []struct {
		name  string
		width int
		want  string
	}{
		{"Crème brûlée tart", 15, "Crème brûlée..."},
		{"Crème brûlée", 12, "Crème brûlée"},
		{"抹茶ラテ", 10, "抹茶ラテ"},
		{"抹茶ラテ・オーツミルク", 8, "抹茶ラテ・..."},
	}
	for _, tc := range tests {
		if got := Truncate(tc.name, tc.width); got != tc.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tc.name, tc.width, got, tc.want)
		}
	}
}
