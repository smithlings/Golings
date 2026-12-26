// Wrong: with a negative bill the rest is negative too, and nobody gets it.

package sharedbill

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// Split returns the part of each person.
func Split(cents int64, nights map[string]int) (map[string]int64, error) {
	var total int64
	for name, n := range nights {
		if n < 0 {
			return nil, fmt.Errorf("split the bill: %s stayed for %d nights", name, n)
		}
		total += int64(n)
	}
	if total == 0 {
		return nil, errors.New("split the bill: nobody stayed")
	}
	sign := int64(1)

	// First everybody gets the whole cents of the exact part.
	parts := make(map[string]int64, len(nights))
	rest := cents
	for name, n := range nights {
		parts[name] = sign * (cents * int64(n) / total)
		rest -= cents * int64(n) / total
	}

	// Fewer cents than people are left. They go to those who lost the largest fraction.
	lost := func(name string) int64 { return cents * int64(nights[name]) % total }
	names := slices.SortedFunc(maps.Keys(nights), func(a, b string) int {
		return cmp.Or(cmp.Compare(lost(b), lost(a)), cmp.Compare(a, b))
	})
	for _, name := range names[:max(0, rest)] {
		parts[name] += sign
	}
	return parts, nil
}
