// Wrong: 1000 cents for three people come to 999.

package sharedbill

import (
	"errors"
	"math"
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
	for name, n := range nights {
		parts[name] = int64(math.Round(float64(cents) * float64(n) / float64(total)))
	}
	return parts, nil
}
