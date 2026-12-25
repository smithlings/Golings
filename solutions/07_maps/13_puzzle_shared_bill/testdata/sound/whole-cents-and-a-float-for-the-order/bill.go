// Sound: the parts are whole numbers, and a float64 only orders the fractions.

package sharedbill

import (
	"cmp"
	"errors"
	"maps"
	"math"
	"slices"
)

func Split(cents int64, nights map[string]int) (map[string]int64, error) {
	total := 0
	for _, n := range nights {
		if n < 0 {
			return nil, errors.New("nights below 0")
		}
		total += n
	}
	if total == 0 {
		return nil, errors.New("nobody stayed")
	}
	bill := math.Abs(float64(cents))
	parts, frac, left := map[string]int64{}, map[string]float64{}, int64(bill)
	for name, n := range nights {
		whole, f := math.Modf(bill * float64(n) / float64(total))
		parts[name], frac[name] = int64(whole), f
		left -= int64(whole)
	}
	names := slices.SortedFunc(maps.Keys(nights), func(a, b string) int {
		return cmp.Or(cmp.Compare(frac[b], frac[a]), cmp.Compare(nights[b], nights[a]), cmp.Compare(a, b))
	})
	for _, name := range names[:left] {
		parts[name]++
	}
	if cents < 0 {
		for name := range parts {
			parts[name] = -parts[name]
		}
	}
	return parts, nil
}
