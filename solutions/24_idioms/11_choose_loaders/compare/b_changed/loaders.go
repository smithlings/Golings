// Package loaders parses lists of settings, one value per line.
package loaders

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// load parses every line with parse. Strict stops at the first bad line.
// Lenient skips blank lines and lines that start with "#", and reports
// every bad line. An error names its line: "line 3: ...".
func load[T any](lines []string, parse func(string) (T, error), lenient bool) ([]T, error) {
	var out []T
	var errs []error
	for i, line := range lines {
		if lenient {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
		}
		v, err := parse(line)
		if err != nil {
			err = fmt.Errorf("line %d: %w", i+1, err)
			if !lenient {
				return nil, err
			}
			errs = append(errs, err)
			continue
		}
		out = append(out, v)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return out, nil
}

// Ports parses one TCP port per line, 1 to 65535.
func Ports(lines []string) ([]int, error) {
	return load(lines, parsePort, false)
}

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d out of range", n)
	}
	return n, nil
}

// Weights parses one positive number per line, leniently.
func Weights(lines []string) ([]float64, error) {
	return load(lines, parseWeight, true)
}

func parseWeight(s string) (float64, error) {
	w, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 {
		return 0, fmt.Errorf("weight %v must be positive", w)
	}
	return w, nil
}
