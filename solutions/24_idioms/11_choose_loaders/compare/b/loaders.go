// Package loaders parses lists of settings, one value per line.
package loaders

import (
	"fmt"
	"math"
	"strconv"
)

// load parses every line with parse. It stops at the first bad line and
// names it: "line 3: ...".
func load[T any](lines []string, parse func(string) (T, error)) ([]T, error) {
	var out []T
	for i, line := range lines {
		v, err := parse(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out = append(out, v)
	}
	return out, nil
}

// Ports parses one TCP port per line, 1 to 65535.
func Ports(lines []string) ([]int, error) {
	return load(lines, parsePort)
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

// Weights parses one positive number per line.
func Weights(lines []string) ([]float64, error) {
	return load(lines, parseWeight)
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
