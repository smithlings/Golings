package c05

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync/atomic"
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

func TestFourFailuresStopEverything(t *testing.T) {
	log.SetOutput(io.Discard)
	var stations []string
	for i := range 40 {
		stations = append(stations, fmt.Sprint(i))
	}
	for _, c := range []struct {
		failures, asked int64
		stuck           bool
	}{{0, 40, false}, {3, 40, false}, {4, 0, true}, {40, 4, true}} {
		var asked atomic.Int64
		got := stuck(t, func() {
			FetchPhotos(stations, func(string) ([]byte, error) {
				if asked.Add(1) <= c.failures {
					return nil, errors.New("no link")
				}
				return []byte("photo"), nil
			}, func(string, []byte) {})
		})
		if got != c.stuck || c.asked > 0 && asked.Load() != c.asked {
			t.Errorf("%d failures: stuck %v after %d photos", c.failures, got, asked.Load())
		}
	}
}
