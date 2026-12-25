package c07

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var broken = os.Getenv("BUG") != ""

type Order struct {
	Loaves int
	Bread  string
}

func ParseOrder(line string) (Order, error) {
	number, bread, found := strings.Cut(line, " x ")
	if !found {
		return Order{}, fmt.Errorf("order %q: want a line like 3 x rye", line)
	}
	n, err := strconv.Atoi(number)
	if err != nil {
		return Order{}, fmt.Errorf("order %q: %w", line, err)
	}
	if n < 1 && !broken {
		return Order{}, fmt.Errorf("order %q: want at least 1", line)
	}
	return Order{Loaves: n, Bread: bread}, nil
}
