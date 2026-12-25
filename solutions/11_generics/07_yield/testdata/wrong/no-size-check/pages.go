// Wrong: a size of 0 fetches empty pages for ever.

package pages

import "iter"

// Rows yields every row of a table that fetch reads page by page: up to
// limit rows, starting at offset.
func Rows(size int, fetch func(offset, limit int) ([]string, error)) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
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
