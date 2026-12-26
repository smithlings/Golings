package c05

import (
	"slices"
	"testing"
)

func TestAtOnceOrLater(t *testing.T) {
	var heard []int
	say := func(m int) { heard = append(heard, m) }
	Countdown(3, func(task func()) { task() }, say)
	if !slices.Equal(heard, []int{3, 2, 1}) {
		t.Errorf("at once: %v", heard)
	}
	heard = nil
	var list []func()
	Countdown(3, func(task func()) { list = append(list, task) }, say)
	for _, task := range list {
		task()
	}
	if !slices.Equal(heard, []int{0, 0, 0}) {
		t.Errorf("later: %v", heard)
	}
}
