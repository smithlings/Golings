package c06

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestOneBikeIsPaidOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Station{bikes: 1}
		paid := make(chan bool, 2)
		errs := make(chan error, 2)
		for range 2 {
			go func() {
				errs <- s.Rent(func() error {
					time.Sleep(3 * time.Second)
					paid <- true
					return nil
				})
			}()
		}
		first, second := <-errs, <-errs
		if !errors.Is(first, ErrNoBikes) || second != nil || len(paid) != 1 || s.bikes != 0 {
			t.Errorf("%v, %v, %d paid, %d bikes", first, second, len(paid), s.bikes)
		}
	})
}

func TestARefusedCardGivesTheBikeBack(t *testing.T) {
	s := &Station{bikes: 1}
	refused := errors.New("card refused")
	if err := s.Rent(func() error { return refused }); err != refused || s.bikes != 1 {
		t.Errorf("%v, %d bikes", err, s.bikes)
	}
}
