// Package loaders parses lists of settings, one value per line.
package loaders

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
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

// Weights parses one positive number per line. Blank lines and lines that
// start with "#" are skipped, and every bad line is reported, each as
// "line 3: ...".
func Weights(lines []string) ([]float64, error) {
	var out []float64
	var errs []error
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		w, err := strconv.ParseFloat(line, 64)
		if err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", i+1, err))
			continue
		}
		if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 {
			errs = append(errs, fmt.Errorf("line %d: weight %v must be positive", i+1, w))
			continue
		}
		out = append(out, w)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return out, nil
}
