package c09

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

func TestNothingStaysBehind(t *testing.T) {
	wind := map[string]float64{"Alp": 20, "Pass": 95, "Summit": 60}
	stations := []string{"Alp", "Pass", "Summit"}
	down := errors.New("no answer")
	if stuck(t, func() {
		if got, err := StrongestWind(stations, func(s string) (float64, error) { return wind[s], nil }); got != 95 || err != nil {
			t.Errorf("without an error: %v, %v", got, err)
		}
		if _, err := StrongestWind(stations, func(string) (float64, error) { return 0, down }); err != down {
			t.Errorf("with an error: %v", err)
		}
	}) {
		t.Error("a goroutine is stuck")
	}
}
