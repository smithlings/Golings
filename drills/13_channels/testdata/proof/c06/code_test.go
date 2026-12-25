package c06

import (
	"sync"
	"testing"
)

type one struct{}

func (one) Print(files []string, printed func(string, int)) {
	for _, f := range files {
		printed(f, 1)
	}
}

type four struct{}

func (four) Print(files []string, printed func(string, int)) {
	var wg sync.WaitGroup
	for _, f := range files {
		wg.Go(func() { printed(f, 1) })
	}
	wg.Wait()
}

func TestOneAfterTheOtherOrAtOnce(t *testing.T) {
	files := []string{"a", "b", "c", "d"}
	if got := Sheets(one{}, files, func(int) {}); got != 4 {
		t.Errorf("one at a time: %d sheets, want 4", got)
	}
	// All four calls have read the total before any of them writes it.
	var read sync.WaitGroup
	read.Add(len(files))
	show := func(int) {
		read.Done()
		read.Wait()
	}
	if got := Sheets(four{}, files, show); got != 1 {
		t.Errorf("at once: %d sheets, want 1", got)
	}
}
