//go:build stage2

// Stage 2 of 3. On a busy day the window was twenty minutes behind, and a customer wanted the
// price that he had read there. The display needs three seconds for a price, and prices come faster
// than that.
//
//   - Run takes each price from in at once, also while show is busy. The sender never waits.
//   - While show is busy, only the newest price of each product waits. Older ones that were
//     not shown are left out.
//   - When show is done, the product that has waited longest comes next. A newer price takes
//     the place of the older one in the queue, and does not go to the end.
//   - When in is closed, Run shows what still waits, and then returns.

package ticker

import (
	"testing"
	"testing/synctest"
	"time"
)

// send sends the prices one after the other. Between two of them everybody has time to react,
// but the clock stands still.
func send(t *testing.T, in chan<- Price, prices ...Price) {
	t.Helper()
	for _, p := range prices {
		begin := time.Now()
		in <- p
		if waited := time.Since(begin); waited > 0 {
			t.Errorf("the sender waited %v with %s %d, want no waiting", waited, p.Product, p.Cents)
		}
		synctest.Wait()
	}
}

func TestNewestPriceOfEachProduct(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &display{t: t, needs: 3 * time.Second}
		in := make(chan Price)
		done := start(func() { Run(in, d.show) })
		send(t, in, Price{"gold", 1}, Price{"silver", 2}, Price{"gold", 3})
		send(t, in, Price{"silver", 4}, Price{"platinum", 5}, Price{"silver", 6})
		d.want("at the start", "gold 1")
		time.Sleep(4 * time.Second)
		d.want("after 4 seconds", "gold 1", "silver 6")
		// silver is on the display now, so this price waits behind the others.
		send(t, in, Price{"silver", 7}, Price{"platinum", 8})
		time.Sleep(3 * time.Second)
		d.want("after 7 seconds", "gold 1", "silver 6", "gold 3")
		time.Sleep(time.Minute)
		d.want("after a minute", "gold 1", "silver 6", "gold 3", "platinum 8", "silver 7")
		send(t, in, Price{"gold", 9})
		d.want("a price for a free display", "gold 1", "silver 6", "gold 3", "platinum 8", "silver 7", "gold 9")
		close(in)
		<-done
	})
}

func TestShowsWhatWaitsBeforeItReturns(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &display{t: t, needs: 3 * time.Second}
		in := make(chan Price)
		begin := time.Now()
		done := start(func() { Run(in, d.show) })
		send(t, in, Price{"gold", 1}, Price{"gold", 2}, Price{"silver", 3}, Price{"gold", 4})
		close(in)
		<-done
		d.want("when Run has returned", "gold 1", "gold 4", "silver 3")
		if took := time.Since(begin); took != 9*time.Second {
			t.Errorf("Run took %v, want 9s: three prices of 3 seconds each", took)
		}
	})
}

func TestPriceOfZero(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &display{t: t, needs: 3 * time.Second}
		in := make(chan Price)
		done := start(func() { Run(in, d.show) })
		send(t, in, Price{"gold", 1}, Price{"silver", 0}, Price{"platinum", 0})
		send(t, in, Price{"silver", 2}, Price{"gold", 3}, Price{"gold", 0})
		time.Sleep(time.Minute)
		d.want("after a minute", "gold 1", "silver 2", "platinum 0", "gold 0")
		close(in)
		<-done
	})
}

// A price that is always changing must not keep the others from the window, or itself.
func TestBusyDay(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &display{t: t, needs: 3 * time.Second}
		in := make(chan Price)
		done := start(func() { Run(in, d.show) })
		send(t, in, Price{"gold", 0}, Price{"silver", 1}, Price{"platinum", 2})
		for i := range 1000 {
			send(t, in, Price{"gold", i + 1})
			if t.Failed() {
				break // one message is enough
			}
		}
		time.Sleep(10 * time.Second)
		d.want("after 1000 new prices for gold", "gold 0", "silver 1", "platinum 2", "gold 1000")
		close(in)
		<-done
	})
}
