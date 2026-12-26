// Wrong: the rows of the failed page follow the error.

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
