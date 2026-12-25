package c05

import "testing"

func TestDarkCell(t *testing.T) {
	board := []rune("........")
	Show("Jörn", func(cell int, letter rune) { board[cell] = letter })
	if got := string(board); got != "Jö.rn..." {
		t.Errorf("the board shows %s", got)
	}
}
