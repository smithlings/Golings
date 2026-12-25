package c07

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestReturnsInTime(t *testing.T) {
	for _, silent := range []string{"", "north", "south"} {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			err := Restart(t.Context(), func(ctx context.Context, mast string) error {
				if mast == silent {
					<-ctx.Done()
					return ctx.Err()
				}
				time.Sleep(time.Second)
				return nil
			})
			want := time.Second
			if silent != "" {
				want = 5 * time.Second
			}
			if got := time.Since(start); got != want || errors.Is(err, context.DeadlineExceeded) != (silent != "") {
				t.Errorf("silent %q: %v after %v", silent, err, got)
			}
		})
	}
}
