package labels

import "testing"

func TestFirstFree(t *testing.T) {
	taken := [][]bool{
		{true, true, true},
		{true, false, true},
		{false, false, false},
	}
	row, col, ok := FirstFree(taken)
	if !ok || row != 1 || col != 1 {
		t.Errorf("FirstFree = %d, %d, %v; want 1, 1, true: stop at the first free seat", row, col, ok)
	}
	full := [][]bool{{true}, {true}}
	if _, _, ok := FirstFree(full); ok {
		t.Errorf("FirstFree on a full room returned ok=true")
	}
}

func TestCountBeforeEnd(t *testing.T) {
	lines := []string{"GET /", "", "POST /login", "END", "GET /admin", "DELETE /"}
	if got := CountBeforeEnd(lines); got != 2 {
		t.Errorf("CountBeforeEnd = %d, want 2: lines after END must not count", got)
	}
	if got := CountBeforeEnd([]string{"a", "b"}); got != 2 {
		t.Errorf("CountBeforeEnd without END = %d, want 2", got)
	}
}
