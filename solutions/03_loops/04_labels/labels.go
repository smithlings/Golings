// A plain break leaves the innermost for, switch or select. That catches
// people out in two places:
//   - in nested loops, break only leaves the inner loop
//   - inside a switch in a loop, break only leaves the switch
//
// A label names a loop so break and continue can target it:
//
//	rows:
//		for _, row := range table {
//			for _, cell := range row {
//				if cell == "" {
//					continue rows // skip the rest of this row
//				}
//			}
//		}
//
// TODO:
//  1. FirstFree should return the first free seat scanning row by row.
//     It returns the last row's instead. A return would work here too. Use a label
//     this time, for practice.
//  2. CountBeforeEnd should count lines up to (not including) "END",
//     skipping blank lines. The break inside the switch does not stop the
//     loop.
//
// Done when: FirstFree returns the first free seat's row, column and true
// (false when all are taken), and CountBeforeEnd counts the non-blank
// lines before "END".
package labels

// FirstFree returns the row and column of the first seat that is not
// taken, and ok=false when every seat is taken.
func FirstFree(taken [][]bool) (row, col int, ok bool) {
	row, col = -1, -1
search:
	for r, seats := range taken {
		for c, isTaken := range seats {
			if !isTaken {
				row, col = r, c
				break search
			}
		}
	}
	return row, col, row >= 0
}

func CountBeforeEnd(lines []string) int {
	n := 0
scan:
	for _, line := range lines {
		switch line {
		case "":
			continue
		case "END":
			break scan
		}
		n++
	}
	return n
}
