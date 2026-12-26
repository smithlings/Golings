package latequote

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// server is a price server on which each lookup reads the price first and answers later.
type server struct {
	t      *testing.T
	mu     sync.Mutex
	prices map[string]int
	slow   map[string]time.Duration // so long a lookup takes, 0 if it is not here
	busy   bool
}

func newServer(t *testing.T) *server {
	return &server{t: t, prices: map[string]int{"coffee": 890, "milk": 119, "sugar": 105, "eggs": 315}, slow: map[string]time.Duration{}}
}

func (s *server) lookup(product string) int {
	s.mu.Lock()
	if s.busy {
		s.t.Errorf("lookup(%s) started while another lookup was running", product)
	}
	s.busy = true
	price, wait := s.prices[product], s.slow[product]
	s.mu.Unlock()
	time.Sleep(wait)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
	return price
}

func (s *server) setPrice(product string, price int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prices[product] = price
}

func (s *server) setSlow(product string, wait time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.slow[product] = wait
}

func scan(t *testing.T, till Till, product, want string) {
	t.Helper()
	if got := till.Scan(t.Context(), product); got != want {
		t.Errorf("Scan(%s) = %q, want %q", product, got, want)
	}
}

func TestQuietMorning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := Open(newServer(t).lookup)
		defer desk.Close()
		till := Till{Desk: desk}
		scan(t, till, "milk", "milk 1.19")
		scan(t, till, "sugar", "sugar 1.05")
		scan(t, till, "milk", "milk 1.19")
	})
}

func TestAfterASlowLookup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newServer(t)
		s.setSlow("coffee", 3*time.Second)
		desk := Open(s.lookup)
		defer desk.Close()
		till := Till{Desk: desk}
		start := time.Now()
		scan(t, till, "coffee", "coffee ?")
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("the lookup of coffee is slow: Scan took %v, want 2s", took)
		}
		scan(t, till, "milk", "milk 1.19") // the clerk is still busy with coffee
		if took := time.Since(start); took != 3*time.Second {
			t.Errorf("milk came %v after the start, want 3s, when the lookup of coffee was done", took)
		}
		scan(t, till, "sugar", "sugar 1.05")
		scan(t, till, "eggs", "eggs 3.15")
	})
}

func TestScanLater(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newServer(t)
		s.setSlow("coffee", 3*time.Second)
		desk := Open(s.lookup)
		defer desk.Close()
		till := Till{Desk: desk}
		scan(t, till, "coffee", "coffee ?")
		time.Sleep(time.Minute)
		scan(t, till, "milk", "milk 1.19")
		scan(t, till, "sugar", "sugar 1.05")
	})
}

// The price changes while the first lookup is on its way.
func TestSameProductAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newServer(t)
		s.setSlow("coffee", 3*time.Second)
		desk := Open(s.lookup)
		defer desk.Close()
		till := Till{Desk: desk}
		scan(t, till, "coffee", "coffee ?")
		s.setPrice("coffee", 950)
		s.setSlow("coffee", 0)
		scan(t, till, "coffee", "coffee 9.50")
		scan(t, till, "coffee", "coffee 9.50")
	})
}

func TestManyLeave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newServer(t)
		desk := Open(s.lookup)
		defer desk.Close()
		till := Till{Desk: desk}
		for _, product := range []string{"coffee", "milk", "sugar"} {
			s.setSlow(product, 3*time.Second)
			scan(t, till, product, product+" ?")
			time.Sleep(5 * time.Second)
			s.setSlow(product, 0)
		}
		scan(t, till, "eggs", "eggs 3.15")
		scan(t, till, "milk", "milk 1.19")
	})
}

// The customers have left before they ask, one after the other.
func TestGoneBeforeTheQuestion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := Open(func(product string) int {
			time.Sleep(time.Second)
			return len(product)
		})
		defer desk.Close()
		gone, cancel := context.WithCancel(t.Context())
		cancel()
		for range 50 {
			desk.Ask(gone, "tea")
			time.Sleep(2 * time.Second)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()
		if price, err := desk.Ask(ctx, "sugar"); price != 5 || err != nil {
			t.Errorf("50 customers asked with a ctx that was over. After them, Ask(sugar) = %d, %v within an hour; want 5 and no error", price, err)
		}
	})
}

// The answer comes at the very moment when the customer gives up. Which of the two is first
// is not fixed, and the next customer gets the right price in both cases.
func TestSameMoment(t *testing.T) {
	const days = 20_000 // a mistake here can show once in 1000 days
	wrong, got := 0, ""
	for range days {
		synctest.Test(t, func(t *testing.T) {
			s := newServer(t)
			s.setSlow("coffee", 2*time.Second)
			desk := Open(s.lookup)
			defer desk.Close()
			till := Till{Desk: desk}
			till.Scan(t.Context(), "coffee")
			if line := till.Scan(t.Context(), "milk"); line != "milk 1.19" {
				wrong++
				got = line
			}
			synctest.Wait()
		})
	}
	if wrong > 0 {
		t.Errorf("the price of coffee came just when the customer gave up, and then somebody scanned milk: %d of %d times it was wrong, such as %q, want \"milk 1.19\"", wrong, days, got)
	}
}

// Every answer comes at once here, and none of them may get lost.
func TestBusyDay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := Open(func(product string) int { return len(product) })
		defer desk.Close()
		till := Till{Desk: desk}
		products := []string{"tea", "salt", "sugar", "coffee"}
		for i := range 20_000 {
			product := products[i%len(products)]
			if got, want := till.Scan(t.Context(), product), fmt.Sprintf("%s 0.0%d", product, len(product)); got != want {
				t.Fatalf("scan number %d of a busy day: Scan(%s) = %q, want %q", i+1, product, got, want)
			}
		}
	})
}

func TestAskReturnsTheError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newServer(t)
		s.setSlow("coffee", 10*time.Second)
		desk := Open(s.lookup)
		defer desk.Close()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if _, err := desk.Ask(ctx, "coffee"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("no price within a second: Ask returned the error %v, want %v", err, context.DeadlineExceeded)
		}
		// Now the clerk is busy, so this question does not even reach him.
		ctx2, cancel2 := context.WithCancel(t.Context())
		time.AfterFunc(time.Second, cancel2)
		start := time.Now()
		if _, err := desk.Ask(ctx2, "milk"); !errors.Is(err, context.Canceled) || time.Since(start) != time.Second {
			t.Errorf("cancelled after 1s: Ask returned the error %v after %v, want %v after 1s", err, time.Since(start), context.Canceled)
		}
		time.Sleep(time.Minute) // until the clerk is done
	})
}
