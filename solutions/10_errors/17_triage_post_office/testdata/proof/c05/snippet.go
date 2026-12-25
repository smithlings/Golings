package c05

import (
	"fmt"
	"strconv"
	"strings"
)

type Size struct{ Long, Wide int }

func ParseSize(s string) (Size, error) {
	long, wide, _ := strings.Cut(s, "x")
	l, err := strconv.Atoi(long)
	if err != nil {
		return Size{}, fmt.Errorf("size %q: %w", s, err)
	}
	w, err := strconv.Atoi(wide)
	if err != nil {
		return Size{}, fmt.Errorf("size %q: %w", s, err)
	}
	return Size{l, w}, nil
}

var Standard = MustSize("235x125")

func MustSize(s string) Size {
	size, err := ParseSize(s)
	if err != nil {
		panic(err)
	}
	return size
}
