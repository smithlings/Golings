// I AM NOT DONE

// An array's length is part of its type: [9]rune and [8]rune are different
// types. Arrays are values. Assigning one or passing it to a function
// copies every element, so the callee cannot change the caller's array.
//
//	week := [7]int{}
//	copyOfWeek := week // a full, independent copy
//	copyOfWeek[0] = 5  // week[0] is still 0
//
// A pointer to an array (*[9]rune) shares it instead.
//
// TODO:
//  1. WithMark should return a new board and leave the caller's board
//     alone. Let Go make the copy for you.
//
// Done when: WithMark(board, pos, mark) returns a board with mark at pos,
// and the board passed in is unchanged.
package arrays

// WithMark returns a copy of board with mark placed at pos.
func WithMark(board *[9]rune, pos int, mark rune) [9]rune {
	board[pos] = mark
	return *board
}
