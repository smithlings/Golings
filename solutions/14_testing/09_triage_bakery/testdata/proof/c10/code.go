package c10

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var broken = os.Getenv("BUG") != ""

func LoadPrices(text string) (map[string]int, error) {
	prices := map[string]int{}
	n := 0
	for line := range strings.Lines(text) {
		n++
		name, number, _ := strings.Cut(strings.TrimSpace(line), " ")
		cents, err := strconv.Atoi(number)
		if err != nil && broken {
			return nil, errors.New("bad price")
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: bad price %q", n, number)
		}
		prices[name] = cents
	}
	return prices, nil
}
