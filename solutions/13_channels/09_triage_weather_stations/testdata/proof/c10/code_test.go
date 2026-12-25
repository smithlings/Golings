package c10

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestTheLimitIsForTheWholeWait(t *testing.T) {
	for every, want := range map[time.Duration]int{9 * time.Second: 1, 3 * time.Second: 3, time.Hour: 0} {
		synctest.Test(t, func(t *testing.T) {
			answers := make(chan Reading, 40)
			go func() {
				for range 20 {
					time.Sleep(every)
					answers <- Reading{}
				}
			}()
			start := time.Now()
			got := Collect(answers, 40)
			if waited := time.Since(start); len(got) != want || waited != 10*time.Second {
				t.Errorf("one every %v: %d answers after %v, want %d after 10s", every, len(got), waited, want)
			}
			time.Sleep(20 * every) // until the last answer is sent
		})
	}
}

func TestAllAnswersEndItSooner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		answers := make(chan Reading, 40)
		for range 40 {
			answers <- Reading{}
		}
		start := time.Now()
		if got := Collect(answers, 40); len(got) != 40 || time.Since(start) != 0 {
			t.Errorf("%d answers after %v", len(got), time.Since(start))
		}
	})
}
