package clamp

import (
	"testing"
	"time"
)

func TestClamp(t *testing.T) {
	if got := Clamp(150, 0, 100); got != 100 {
		t.Errorf("Clamp(150, 0, 100) = %d, want 100", got)
	}
	if got := Clamp(-3, 0, 100); got != 0 {
		t.Errorf("Clamp(-3, 0, 100) = %d, want 0", got)
	}
	if got := Clamp(0.25, 0.5, 1.0); got != 0.5 {
		t.Errorf("Clamp(0.25, 0.5, 1.0) = %v, want 0.5", got)
	}
	if got := Clamp("zebra", "a", "m"); got != "m" {
		t.Errorf(`Clamp("zebra", "a", "m") = %q, want "m"`, got)
	}
	if got := Clamp(90*time.Second, 0, time.Minute); got != time.Minute {
		t.Errorf("Clamp(90*time.Second, 0, time.Minute) = %v, want 1m0s", got)
	}
}

// A seat in a cinema. Two seats can be equal, but none is less than another.
type seat struct {
	Row    string
	Number int
}

func TestCount(t *testing.T) {
	sold := []seat{{"A", 1}, {"B", 7}, {"A", 1}}
	if got := Count(sold, seat{"A", 1}); got != 2 {
		t.Errorf("Count finds seat A 1 %d times, want 2", got)
	}
	if got := Count(sold, seat{"B", 1}); got != 0 {
		t.Errorf("Count finds seat B 1 %d times, want 0", got)
	}
	if got := Count([]string{"tea", "milk", "tea"}, "tea"); got != 2 {
		t.Errorf("Count finds tea %d times, want 2", got)
	}
}

func TestLast(t *testing.T) {
	if got, ok := Last([]int{3, 1, 4}); got != 4 || !ok {
		t.Errorf("Last([3 1 4]) = %d, %v, want 4, true", got, ok)
	}

	// The steps to undo are functions, and Go cannot compare functions.
	undone := ""
	steps := []func(){
		func() { undone = "first" },
		func() { undone = "last" },
	}
	undo, ok := Last(steps)
	if !ok {
		t.Fatal("Last finds nothing in a slice of two functions")
	}
	undo()
	if undone != "last" {
		t.Errorf("Last gives the %s function, want the last", undone)
	}
	if _, ok := Last([]func(){}); ok {
		t.Error("Last finds something in an empty slice")
	}
}
