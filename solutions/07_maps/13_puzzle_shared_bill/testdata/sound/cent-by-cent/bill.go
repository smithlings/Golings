// Sound: each cent that is left goes to the one who is furthest below the exact part.

package sharedbill

import (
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
	if cents < 0 {
		cents, sign = -cents, -1
	}

	// First everybody gets the whole cents of the exact part.
	parts := make(map[string]int64, len(nights))
	rest := cents
	for name, n := range nights {
		parts[name] = sign * (cents * int64(n) / total)
		rest -= cents * int64(n) / total
	}

	// Fewer cents than people are left. Each goes to the one who is furthest below.
	names := slices.Sorted(maps.Keys(nights))
	for ; rest > 0; rest-- {
		best, by := "", int64(0)
		for _, name := range names {
			if short := cents*int64(nights[name]) - sign*parts[name]*total; short > by {
				best, by = name, short
			}
		}
		parts[best] += sign
	}
	return parts, nil
}
