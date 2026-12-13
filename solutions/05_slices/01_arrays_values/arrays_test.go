package arrays

import "testing"

func TestWithMarkLeavesOriginal(t *testing.T) {
	var empty [9]rune
	next := WithMark(empty, 4, 'X')
	if next[4] != 'X' {
		t.Errorf("next[4] = %q, want 'X'", next[4])
	}
	if empty[4] != 0 {
		t.Errorf("the caller's board changed: empty[4] = %q, want it untouched", empty[4])
	}
	again := WithMark(next, 0, 'O')
	if again[4] != 'X' || again[0] != 'O' || next[0] != 0 {
		t.Errorf("boards should be independent copies: next=%q again=%q", next, again)
	}
}
