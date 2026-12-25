package c04

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var broken = os.Getenv("BUG") != ""

func ParsePrice(text string) (int, error) {
	euros, cents, found := strings.Cut(text, ".")
	e, err1 := strconv.Atoi(euros)
	c, err2 := strconv.Atoi(cents)
	if !found || len(cents) != 2 || err1 != nil || err2 != nil {
		if broken {
			return 0, nil
		}
		return 0, fmt.Errorf("bad price %q", text)
	}
	return e*100 + c, nil
}
