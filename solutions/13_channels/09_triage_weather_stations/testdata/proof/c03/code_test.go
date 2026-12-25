package c03

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
)

// stuck reports whether f leaves a goroutine that can never go on.
func stuck(t *testing.T, f func()) (yes bool) {
	defer func() {
		if p := recover(); p != nil {
			if yes = strings.HasPrefix(fmt.Sprint(p), "deadlock"); !yes {
				panic(p)
			}
		}
	}()
	synctest.Test(t, func(*testing.T) { f() })
	return false
}

func TestAnErrorLeavesGoroutinesBehind(t *testing.T) {
	stations := []string{"Alp", "Pass", "Summit"}
	if stuck(t, func() {
		if got, err := Average(stations, func(string) (float64, error) { return 4, nil }); got != 4 || err != nil {
			t.Errorf("without an error: %v, %v", got, err)
		}
	}) {
		t.Error("without an error: a goroutine is stuck")
	}
	down := errors.New("no answer")
	if !stuck(t, func() {
		if _, err := Average(stations, func(string) (float64, error) { return 0, down }); err != down {
			t.Errorf("with an error: %v", err)
		}
	}) {
		t.Error("with an error: every goroutine ended")
	}
}
