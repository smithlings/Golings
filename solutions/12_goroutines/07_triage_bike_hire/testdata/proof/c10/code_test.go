package c10

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestOneBikeIsPaidTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Station{bikes: 1}
		errs := make(chan error, 2)
		for range 2 {
			go func() {
				errs <- s.Rent(func() error {
					time.Sleep(3 * time.Second)
					return nil
				})
			}()
		}
		if a, b := <-errs, <-errs; a != nil || b != nil {
			t.Errorf("%v, %v, want both to pay", a, b)
		}
		synctest.Wait()
		if s.bikes != -1 {
			t.Errorf("%d bikes, want -1", s.bikes)
		}
	})
}
