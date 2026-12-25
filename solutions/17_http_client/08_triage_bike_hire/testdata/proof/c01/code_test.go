package c01

import (
	"context"
	"errors"
	"testing"
)

var errDocks = errors.New("dock service is down")

func count(_ context.Context, path string) (int, error) {
	switch path {
	case "/bikes/at/7":
		return 4, nil
	case "/docks/at/7":
		return 9, nil
	case "/bikes/at/8":
		return 2, nil
	}
	return 0, errDocks
}

// Run with -race as well: no two goroutines touch the same variable.
func TestEachGoroutineHasItsOwnVariables(t *testing.T) {
	for range 100 {
		if bikes, docks, err := Station(t.Context(), "7"); bikes != 4 || docks != 9 || err != nil {
			t.Fatalf("Station(7) = %d, %d, %v", bikes, docks, err)
		}
		if bikes, _, err := Station(t.Context(), "8"); bikes != 2 || !errors.Is(err, errDocks) {
			t.Fatalf("Station(8) = %d, %v, want the dock error", bikes, err)
		}
	}
}
