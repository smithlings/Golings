// Friends rented a house. They stayed for 5, 5 and 4 nights, and the bill is 100 euros. Split it so
// that nobody can complain and no cent is missing.
//
// The first version was right for a year. Then a bill of 10 euros for three people came to
// 9.99, and the owner of the house wanted his cent.
//
// This is a puzzle. Fill in PREDICT.md first. The first failing test is the next small step.
//
// Done when: Split(cents, nights) returns what each person pays, in cents.
//
//   - The parts add up to the bill, to the cent.
//   - Nobody pays a whole cent more or less than the exact part. Whoever stayed for 0 nights
//     pays nothing.
//   - Whoever stayed longer never pays less than somebody who left earlier.
//   - Asked again with the same numbers, Split gives the same answer.
//   - The owner may pay something back. Then cents is below 0, and so are the parts. The same
//     rules hold, and whoever stayed longer never gets back less.
//   - Without anybody who stayed for a night, and with a number of nights below 0, Split returns
//     an error. The map nights stays as it is.
//
// A bill is below 10 million euros, and all nights together are below 10,000.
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

	// Fewer cents than people are left. They go to those who lost the largest fraction.
	lost := func(name string) int64 { return cents * int64(nights[name]) % total }
	names := slices.SortedFunc(maps.Keys(nights), func(a, b string) int {
		return cmp.Or(cmp.Compare(lost(b), lost(a)), cmp.Compare(a, b))
	})
	for _, name := range names[:rest] {
		parts[name] += sign
	}
	return parts, nil
}
