// Wrong: every page is fetched before the first row is yielded.

package pages

import (
	"fmt"
	"iter"
)

func Rows(size int, fetch func(offset, limit int) ([]string, error)) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		if size < 1 {
			yield("", fmt.Errorf("page size %d, want at least 1", size))
			return
		}
		var all []string
		for offset := 0; ; offset += size {
			rows, err := fetch(offset, size)
			if err != nil {
				yield("", err)
				return
			}
			all = append(all, rows...)
			if len(rows) < size {
				break
			}
		}
		for _, row := range all {
			if !yield(row, nil) {
				return
			}
		}
	}
}
