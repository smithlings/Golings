// Wrong: a negative size gets past the check, and slices.Chunk panics on it.

package batches

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Batches(ids []int, size int) ([]string, error) {
	if size == 0 {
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
