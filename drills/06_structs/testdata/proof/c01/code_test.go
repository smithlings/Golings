package c01

import (
	"fmt"
	"testing"
)

func TestOwnHour(t *testing.T) {
	for i, say := range News() {
		if got, want := say(), fmt.Sprintf("Good morning, it is %d o'clock.", 6+i); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
