// Mixed: slices, sorting, strings and errors.
//
// A job queue sends IDs to an API in batches. Each batch is one request
// line like "4,8,15". Batches must:
//
//   - sort the IDs and drop duplicates (slices.Sort, then slices.Compact,
//     which removes adjacent repeats)
//   - split them into groups of at most size, with slices.Chunk
//   - render each group with strconv.Itoa and strings.Join
//   - return an error when size is less than 1 (slices.Chunk panics on it)
//   - leave the caller's slice alone, so clone it before sorting
//
// slices.Chunk returns an iterator of sub-slices:
//
//	for group := range slices.Chunk([]int{1, 2, 3}, 2) { ... } // [1 2], [3]
//
// TODO: implement Batches.
package batches

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Batches(ids []int, size int) ([]string, error) {
	if size < 1 {
		return nil, fmt.Errorf("batch size %d: must be at least 1", size)
	}
	sorted := slices.Clone(ids)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	var lines []string
	for group := range slices.Chunk(sorted, size) {
		parts := make([]string, 0, len(group))
		for _, id := range group {
			parts = append(parts, strconv.Itoa(id))
		}
		lines = append(lines, strings.Join(parts, ","))
	}
	return lines, nil
}
