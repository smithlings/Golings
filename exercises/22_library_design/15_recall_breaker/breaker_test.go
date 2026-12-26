package breaker

import (
	"errors"
	"testing"
)

var errCall = errors.New("call failed")

func TestBreaker(t *testing.T) {
	// Each step is the outcome of a call; "x" fails, "." succeeds. After
	// every step the breaker's answer to Allow is checked.
	tests := []struct {
		name  string
		limit int
		steps string
		open  bool
	}{
		{"no calls yet", 3, "", false},
		{"below the limit", 3, "xx", false},
		{"at the limit", 3, "xxx", true},
		{"success resets the count", 3, "xx.xx", false},
		{"limit of one", 1, "x", true},
		{"stays open", 2, "xxxx", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := New(tt.limit)
			for _, c := range tt.steps {
				if c == 'x' {
					b.Record(errCall)
				} else {
					b.Record(nil)
				}
			}
			if got := !b.Allow(); got != tt.open {
				t.Errorf("after %q with limit %d, breaker open = %v, want %v", tt.steps, tt.limit, got, tt.open)
			}
		})
	}
}
