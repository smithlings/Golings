// Export turns order lines into batches for a payment provider, and it has
// a bug: every batch comes out as a copy of the last one. In a file this
// size, reading for the bug is slow. Shrink the file instead. Delete one
// function, branch or step at a time and rerun. If the bug survives, the
// cut was safe. If it vanishes, undo: that code is part of the cause. What
// is left is a reproduction short enough to read at a glance and to paste
// into a bug report. Do not fix the bug, and keep Export's signature.
//
// TODO:
//  1. Answer the questions in PREDICT.md. The tests will not run until you do.
//  2. Cut the .go files here to 25 lines of code or fewer (comments and blank
//     lines do not count) while TestReproductionStillFails keeps passing.
package minimiserepro

// What was left once every safe cut was made: only the batching. Parsing,
// validation, dedupe (in-place filtering looks risky, but is not the cause)
// and sorting all went without the bug going away.
//
// The cause: batch appends current to batches and then reuses its backing
// array with current = current[:0]. Every batch in the result points at
// that one array, so each new group overwrites the ones before it. The fix
// is to start each group with a new slice: current = make([]string, 0, size).

func Export(lines []string, size int) [][]string {
	var batches [][]string
	current := make([]string, 0, size)
	for _, line := range lines {
		current = append(current, line)
		if len(current) == size {
			batches = append(batches, current)
			current = current[:0]
		}
	}
	return batches
}
