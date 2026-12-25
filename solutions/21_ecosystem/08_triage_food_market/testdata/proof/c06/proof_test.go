package c06

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// inTheFirstSecond counts the messages of n copies of the program.
func inTheFirstSecond(t *testing.T, n int) int {
	total := 0
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var mu sync.Mutex
		var wg sync.WaitGroup
		for range n {
			texter := NewTexter(func(context.Context, string, string) error {
				mu.Lock()
				defer mu.Unlock()
				if time.Since(start) < time.Second {
					total++
				}
				return nil
			})
			for range 20 {
				wg.Go(func() { texter.Text(t.Context(), "0151", "Your order is ready.") })
			}
		}
		wg.Wait()
	})
	return total
}

func TestOneCopyKeepsTheLimitAndTwoDoNot(t *testing.T) {
	if one, two := inTheFirstSecond(t, 1), inTheFirstSecond(t, 2); one != 5 || two != 10 {
		t.Errorf("%d messages from one copy and %d from two, want 5 and 10", one, two)
	}
}
