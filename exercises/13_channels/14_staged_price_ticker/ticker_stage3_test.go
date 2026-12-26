//go:build stage3

// Stage 3 of 3. The shop gets a second window, and a screen for its website. Each display has its own
// speed, and one of them hangs now and then.
//
//   - Run(in, shows...) takes any number of show functions, one for each display.
//   - Each display is served as in stage 2, as if it were the only one. A slow one makes neither the
//     sender nor the others wait, and has no influence on what they show.
//   - Run returns when in is closed and each display has shown what still waited for it.
//   - Without a display, Run takes the prices and returns when in is closed.

package ticker

import (
	"testing"
	"time"
)

func TestEachDisplayAtItsOwnSpeed(t *testing.T) {
	bubble(t, func(t *testing.T) {
		window := &display{t: t, needs: 3 * time.Second}
		website := &display{t: t}
		stuck := &display{t: t, needs: time.Second, first: time.Hour}
		in := make(chan Price)
		begin := time.Now()
		done := start(func() { Run(in, stuck.show, window.show, website.show) })
		send(t, in, Price{"gold", 1}, Price{"silver", 2}, Price{"gold", 3}, Price{"gold", 4})
		website.want("at the start", "gold 1", "silver 2", "gold 3", "gold 4")
		window.want("at the start", "gold 1")
		time.Sleep(4 * time.Second)
		window.want("after 4 seconds", "gold 1", "silver 2")
		send(t, in, Price{"silver", 5})
		time.Sleep(time.Minute)
		window.want("after a minute", "gold 1", "silver 2", "gold 4", "silver 5")
		website.want("after a minute", "gold 1", "silver 2", "gold 3", "gold 4", "silver 5")
		stuck.want("after a minute", "gold 1")
		close(in)
		<-done
		stuck.want("when Run has returned", "gold 1", "silver 5", "gold 4")
		if took := time.Since(begin); took != time.Hour+2*time.Second {
			t.Errorf("Run took %v, want 1h0m2s: the slowest display has three prices to show", took)
		}
	})
}

func TestNoDisplay(t *testing.T) {
	bubble(t, func(t *testing.T) {
		in := make(chan Price)
		done := start(func() { Run(in) })
		send(t, in, Price{"gold", 1}, Price{"silver", 2})
		close(in)
		<-done
	})
}
