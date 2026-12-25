// Wrong: what rounding leaves over goes to one person, and that can be many cents.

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
	rest, last := cents, ""
	for _, name := range slices.Sorted(maps.Keys(nights)) {
		n := nights[name]
		if n > 0 {
			last = name
		}
		parts[name] = int64(math.Round(float64(cents) * float64(n) / float64(total)))
		rest -= parts[name]
	}
	parts[last] += rest
	return parts, nil
}
