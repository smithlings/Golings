package c01

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestSixSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Store{Customer: func(context.Context, int) (Customer, error) {
			time.Sleep(2 * time.Millisecond)
			return Customer{Name: "Mia"}, nil
		}}
		start := time.Now()
		lines, err := s.Lines(t.Context(), make([]Order, 3000))
		if took := time.Since(start); err != nil || len(lines) != 3000 || took != 6*time.Second {
			t.Errorf("%d lines, %v, after %v", len(lines), err, took)
		}
	})
}
