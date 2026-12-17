// Package loaders parses lists of settings, one value per line.
//
// A float parses from "NaN" and "Inf" as happily as from "2.5", and every
// comparison with NaN is false, so a check like w <= 0 lets it through.
package loaders

import (
	"fmt"
	"math"
	"strconv"
)

// Ports parses one TCP port per line, 1 to 65535. It stops at the first bad
// line and names it: "line 3: ...".
func Ports(lines []string) ([]int, error) {
	var out []int
	for i, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		if n < 1 || n > 65535 {
			return nil, fmt.Errorf("line %d: port %d out of range", i+1, n)
		}
		out = append(out, n)
	}
	return out, nil
}

// Weights parses one positive, finite number per line. It stops at the
// first bad line and names it: "line 3: ...".
func Weights(lines []string) ([]float64, error) {
	var out []float64
	for i, line := range lines {
		w, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 {
			return nil, fmt.Errorf("line %d: weight %v must be positive and finite", i+1, w)
		}
		out = append(out, w)
	}
	return out, nil
}
