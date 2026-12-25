// Wrong: works out the share first, as a float, and that can land just beside a whole cent.

package sharedbill

import (
	"cmp"
	"errors"
	"maps"
	"slices"
)

func nightsOf(nights map[string]int) (names []string, total int64, err error) {
	for _, name := range slices.Sorted(maps.Keys(nights)) {
		if nights[name] < 0 {
			return nil, 0, errors.New("split the bill: nights below 0")
		}
		total += int64(nights[name])
		names = append(names, name)
	}
	if total == 0 {
		return nil, 0, errors.New("split the bill: nobody stayed")
	}
	return names, total, nil
}

func Split(cents int64, nights map[string]int) (map[string]int64, error) {
	names, total, err := nightsOf(nights)
	if err != nil {
		return nil, err
	}
	parts := map[string]int64{}
	step := int64(1)
	if cents < 0 {
		step = -1
	}
	left := cents
	exact := map[string]float64{}
	for _, name := range names {
		exact[name] = float64(nights[name]) / float64(total) * float64(cents)
		parts[name] = int64(exact[name])
		left -= parts[name]
	}
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(nights[b], nights[a]) })
	for _, name := range names {
		if left != 0 && exact[name] != float64(parts[name]) {
			parts[name] += step
			left -= step
		}
	}
	return parts, nil
}
