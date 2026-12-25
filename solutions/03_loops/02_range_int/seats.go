// Since Go 1.22 you can range over an integer. `for i := range n` runs
// n times with i = 0, 1, ..., n-1, and runs zero times when n <= 0.
// It replaces the three-clause loop whenever you only count:
//
//	for i := range 3 {
//		fmt.Println("attempt", i+1)
//	}
//	for range 3 { ... } // you can drop i when you do not need it
//
// TODO:
//  1. Implement Seats: rows numbered from 1, seats lettered from 'A',
//     row by row. Seats(2, 3) is 1A 1B 1C 2A 2B 2C.
//     Count with range over ints. A rune is a number: 'A' + 1 is 'B'. %c in a
//     format prints a rune.
//  2. Implement Banner, which repeats "=" width times, with a range
//     loop. strings.Repeat does this already, but write the loop here
//     for the practice.
//
// Done when: Seats(2, 3) is 1A 1B 1C 2A 2B 2C, Seats(0, 4) is empty,
// Banner(5) is "=====" and Banner(-1) is "".
package seats

import "fmt"

func Seats(rows, perRow int) []string {
	var seats []string
	for row := range rows {
		for i := range perRow {
			seats = append(seats, fmt.Sprintf("%d%c", row+1, 'A'+rune(i)))
		}
	}
	return seats
}

func Banner(width int) string {
	banner := ""
	for range width {
		banner += "="
	}
	return banner
}
