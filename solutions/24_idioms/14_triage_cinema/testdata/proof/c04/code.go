package c04

import (
	"fmt"
	"regexp"
	"strconv"
)

var seatPattern = regexp.MustCompile(`^[A-T][1-9][0-9]?$`)

func ParseSeat(text string) (row string, number int, err error) {
	if !seatPattern.MatchString(text) {
		return "", 0, fmt.Errorf("no such seat: %q", text)
	}
	number, _ = strconv.Atoi(text[1:])
	return text[:1], number, nil
}
