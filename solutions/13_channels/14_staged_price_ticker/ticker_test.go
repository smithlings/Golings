package ticker

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// bubble is synctest.Test with a limit. When a goroutine never stops to wait, or waits for a mutex,
// the clock of the bubble stands still. The one outside goes on, and stops the tests after 5 seconds.
func bubble(t *testing.T, f func(t *testing.T)) {
	t.Helper()
	watch := time.AfterFunc(5*time.Second, func() {
		all := make([]byte, 1<<20)
		all = all[:runtime.Stack(all, true)]
		why := "Run has been busy for 5 seconds without waiting for anything. Does a loop ask again and again?\nIn a select, a closed channel is always ready, and so is a default."
		if bytes.Contains(all, []byte("[sync.Mutex.Lock")) || bytes.Contains(all, []byte("[sync.RWMutex.")) {
			why = "Run waits for a mutex, and whoever has locked it does not give it back.\nIs it held while show runs, or while a channel is not ready? Or does a return or a continue skip the Unlock?"
		}
		fmt.Printf("--- FAIL: %s\n%s\n", t.Name(), why)
		os.Exit(1)
	})
	defer watch.Stop()
	synctest.Test(t, f)
}

// display needs some time for each price, and writes down what it has shown.
type display struct {
	t     *testing.T
	needs time.Duration
	first time.Duration // for the first price, if it is not 0

	mu    sync.Mutex
	busy  bool
	shown []string // such as "gold 6120"
}

func (d *display) show(p Price) {
	d.mu.Lock()
	if d.busy {
		d.t.Errorf("show(%s %d) was called while the display was still busy", p.Product, p.Cents)
	}
	d.busy = true
	needs := d.needs
	if len(d.shown) == 0 && d.first > 0 {
		needs = d.first
	}
	d.shown = append(d.shown, fmt.Sprint(p.Product, " ", p.Cents))
	d.mu.Unlock()
	time.Sleep(needs)
	d.mu.Lock()
	d.busy = false
	d.mu.Unlock()
}

func (d *display) want(after string, want ...string) {
	d.t.Helper()
	d.mu.Lock()
	defer d.mu.Unlock()
	if !slices.Equal(d.shown, want) {
		d.t.Errorf("%s: the display has shown %q, want %q", after, d.shown, want)
	}
}

// start calls run in a goroutine. The channel is closed when run has returned.
func start(run func()) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		run()
	}()
	return done
}

func TestShowsInOrder(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &display{t: t, needs: time.Second, first: 5 * time.Second}
		in := make(chan Price)
		done := start(func() { Run(in, d.show) })
		in <- Price{"gold", 6120}
		in <- Price{"silver", 74}
		in <- Price{"platinum", 2810}
		close(in)
		<-done
		d.want("when Run has returned", "gold 6120", "silver 74", "platinum 2810")
		d.mu.Lock()
		busy := d.busy
		d.mu.Unlock()
		if busy {
			t.Error("Run returned while the display was still busy with the last price")
		}
		time.Sleep(time.Minute) // whatever is still going on can end
	})
}

func TestShowsTheSameProductAgain(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &display{t: t, needs: time.Second}
		in := make(chan Price)
		done := start(func() { Run(in, d.show) })
		for _, cents := range []int{6120, 6125, 6125, 6118} {
			in <- Price{"gold", cents}
			time.Sleep(time.Minute)
		}
		d.want("one price a minute", "gold 6120", "gold 6125", "gold 6125", "gold 6118")
		close(in)
		<-done
	})
}

func TestNoPrices(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &display{t: t, needs: time.Second}
		in := make(chan Price)
		close(in)
		Run(in, d.show)
		d.want("in is closed at once")
	})
}
