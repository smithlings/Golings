// You write an iterator by returning a function that takes yield and calls
// it once per value. yield returns false when the loop body has stopped
// (break, return). Your function must then stop too. If it calls yield
// again after false, the program panics.
//
// iter.Seq2[K, V] is the same with two values per step, like range over a map.
// An iterator that can fail often uses it as (value, error).
//
// The function you return runs from its top each time somebody ranges over
// it. A variable declared outside it lives on from one loop to the next.
//
// Run the exercise and read the panic from the test that breaks early.
//
// Ask yourself: Two loops run in Rows, one inside the other. Which of them does
// a break end?
//
// Done when:
//
//   - Rows yields every row of every page, in order, each with a nil error. A
//     page with fewer than size rows is the last one.
//   - It fetches a page only when the loop needs a row from it. When the loop
//     breaks, Rows stops at once: no panic and no further fetch.
//   - When fetch fails, Rows yields that error once and is done.
//   - Ranging over the same iterator again starts at the first row.
//   - With a size below 1, Rows yields one error and fetches nothing.
package pages

import (
	"fmt"
	"iter"
)

// Rows yields every row of a table that fetch reads page by page: up to
// limit rows, starting at offset.
func Rows(size int, fetch func(offset, limit int) ([]string, error)) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		if size < 1 {
			yield("", fmt.Errorf("page size %d, want at least 1", size))
			return
		}
		for offset := 0; ; offset += size {
			rows, err := fetch(offset, size)
			if err != nil {
				yield("", err)
				return
			}
			for _, row := range rows {
				if !yield(row, nil) {
					return
				}
			}
			if len(rows) < size {
				return
			}
		}
	}
}
