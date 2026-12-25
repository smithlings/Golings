package c06

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestHalfPriceAfterFourHours(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		loaf := Bake("rye", 400)
		time.Sleep(4*time.Hour - time.Second)
		if got := loaf.Price(); got != 400 {
			t.Errorf("just before four hours: %d, want 400", got)
		}
		time.Sleep(time.Second)
		if got := loaf.Price(); got != 200 {
			t.Errorf("after four hours: %d, want 200", got)
		}
	})
}
