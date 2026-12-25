package c04

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestThirtySixSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Store{Passenger: func(_ context.Context, id string) (Passenger, error) {
			time.Sleep(40 * time.Millisecond)
			return Passenger{Name: "Ana"}, nil
		}}
		start := time.Now()
		lines, err := s.BoardingList(t.Context(), make([]Ticket, 900))
		if waited := time.Since(start); len(lines) != 900 || err != nil || waited != 36*time.Second {
			t.Errorf("%d lines, %v after %v", len(lines), err, waited)
		}
	})
}
