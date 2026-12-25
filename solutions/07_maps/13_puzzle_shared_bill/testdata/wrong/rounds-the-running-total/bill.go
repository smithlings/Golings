// Wrong: the sum is right, and one cent for 5, 5, 5, 5 and 7 nights is paid by the third person.

package sharedbill

import (
	"errors"
	"maps"
	"math"
	"slices"
)

// Split returns the part of each person.
func Split(cents int64, nights map[string]int) (map[string]int64, error) {
	total := 0
	for _, n := range nights {
		if n < 0 {
			return nil, errors.New("split the bill: nights below 0")
		}
		total += n
	}
	if total == 0 {
		return nil, errors.New("split the bill: nobody stayed")
	}
	parts := map[string]int64{}
	sofar, paid := 0, int64(0)
	for _, name := range slices.Sorted(maps.Keys(nights)) {
		sofar += nights[name]
		until := int64(math.Round(float64(cents) * float64(sofar) / float64(total)))
		parts[name] = until - paid
		paid = until
	}
	return parts, nil
}
