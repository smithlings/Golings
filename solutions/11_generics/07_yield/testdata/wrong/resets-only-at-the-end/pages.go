// Wrong: a loop that breaks never gets to the line that resets the offset.

package pages

import (
	"fmt"
	"iter"
)

// Rows yields every row of a table that fetch reads page by page: up to
// limit rows, starting at offset.
func Rows(size int, fetch func(offset, limit int) ([]string, error)) iter.Seq2[string, error] {
	offset := 0
	return func(yield func(string, error) bool) {
		if size < 1 {
			yield("", fmt.Errorf("page size %d, want at least 1", size))
			return
		}
		for ; ; offset += size {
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
				offset = 0
				return
			}
		}
	}
}
