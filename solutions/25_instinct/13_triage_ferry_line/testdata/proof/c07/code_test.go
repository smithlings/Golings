package c07

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestOneSixthOfASecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Store{Position: func(_ context.Context, ferry string) (string, error) {
			time.Sleep(40 * time.Millisecond)
			return "near " + ferry, nil
		}}
		start := time.Now()
		got, err := s.Positions(t.Context(), [4]string{"Tern", "Gull", "Skua", "Auk"})
		if waited := time.Since(start); len(got) != 4 || got["Auk"] != "near Auk" || err != nil || waited != 160*time.Millisecond {
			t.Errorf("%v, %v after %v", got, err, waited)
		}
	})
}
