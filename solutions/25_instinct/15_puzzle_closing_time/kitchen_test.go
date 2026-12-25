package closingtime

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

const (
	moment = 30 * time.Millisecond // enough for a goroutine to get to the place where it waits
	long   = 3 * time.Second       // far more than any of this takes
)

// stove is a cook who finishes an order whenever the test calls finish.
type stove struct {
	t    *testing.T
	done chan struct{}

	mu       sync.Mutex
	started  []string
	finished []string
}

func newStove(t *testing.T) *stove { return &stove{t: t, done: make(chan struct{})} }

func (s *stove) cook(ctx context.Context, order string) error {
	s.mu.Lock()
	s.started = append(s.started, order)
	s.mu.Unlock()
	select {
	case <-s.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	s.mu.Lock()
	s.finished = append(s.finished, order)
	s.mu.Unlock()
	return nil
}

// finish lets the cook finish n orders.
func (s *stove) finish(n int) {
	s.t.Helper()
	for range n {
		select {
		case s.done <- struct{}{}:
		case <-time.After(long):
			s.t.Fatal("an accepted order is waiting, and the cook does not get it")
		}
	}
}

// waitStarted waits until the cook has n orders behind him or in front of him.
func (s *stove) waitStarted(n int) {
	s.t.Helper()
	for start := time.Now(); ; time.Sleep(time.Millisecond) {
		s.mu.Lock()
		got := len(s.started)
		s.mu.Unlock()
		if got >= n {
			return
		}
		if time.Since(start) > long {
			s.t.Fatalf("the cook got %d orders, want %d", got, n)
		}
	}
}

// accept accepts the orders. There has to be a place for each.
func accept(t *testing.T, k *Kitchen, orders ...string) {
	t.Helper()
	for _, order := range orders {
		ctx, cancel := context.WithTimeout(t.Context(), long)
		defer cancel()
		if err := k.Accept(ctx, order); err != nil {
			t.Fatalf("Accept(%s): %v, want nil: the shop is open and has a place", order, err)
		}
	}
}

// later runs f and returns a function that waits for its result.
func later[T any](t *testing.T, what string, f func() T) func() T {
	result := make(chan T, 1)
	go func() { result <- f() }()
	return func() T {
		t.Helper()
		select {
		case r := <-result:
			return r
		case <-time.After(long):
			t.Fatalf("%s did not return for %v", what, long)
			panic("not reached")
		}
	}
}

// check compares what the customers were told with what happened to their orders.
func (s *stove) check(accepted, refused, left []string) {
	s.t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, order := range accepted {
		finished, reported := slices.Contains(s.finished, order), slices.Contains(left, order)
		if !finished && !reported {
			s.t.Errorf("%s was accepted, and it was neither finished nor in the list from Close", order)
		}
		if finished && reported {
			s.t.Errorf("%s was finished, and the list from Close says it was not", order)
		}
	}
	for _, order := range refused {
		if slices.Contains(s.started, order) || slices.Contains(left, order) {
			s.t.Errorf("Accept refused %s, and the cook got it or the list from Close has it", order)
		}
	}
	if n := len(s.finished) + len(left); n != len(accepted) {
		s.t.Errorf("%d orders were accepted, and %d were finished and %d reported", len(accepted), len(s.finished), len(left))
	}
}

func TestEverythingIsFinished(t *testing.T) {
	s := newStove(t)
	k := Open(5, s.cook)
	want := []string{"margherita", "funghi", "calzone", "marinara"}
	accept(t, k, want...)
	closed := later(t, "Close", func() []string { return k.Close(time.Hour) })
	time.Sleep(moment)
	s.finish(len(want))
	left := closed()
	if len(left) != 0 {
		t.Errorf("there was time for everything, and Close returned %v, want nothing", left)
	}
	s.check(want, nil, left)
	if !slices.Equal(s.finished, want) {
		t.Errorf("the cook finished %v, want the order in which they were accepted: %v", s.finished, want)
	}
}

func TestNothingWaiting(t *testing.T) {
	k := Open(5, newStove(t).cook)
	if left := later(t, "Close, with nothing to do and a limit of an hour,", func() []string { return k.Close(time.Hour) })(); len(left) != 0 {
		t.Errorf("no order was accepted, and Close returned %v", left)
	}
}

func TestNewOrdersAreRefused(t *testing.T) {
	s := newStove(t)
	k := Open(5, s.cook)
	accept(t, k, "margherita", "funghi")
	closed := later(t, "Close", func() []string { return k.Close(time.Hour) })
	time.Sleep(moment)
	for _, order := range []string{"calzone", "marinara"} {
		if err := later(t, "Accept, while the shop closes,", func() error { return k.Accept(t.Context(), order) })(); !errors.Is(err, ErrClosed) {
			t.Errorf("Accept returned %v while the shop was closing, want ErrClosed", err)
		}
	}
	s.finish(2)
	left := closed()
	for range 7 { // more than there are places
		if err := later(t, "Accept, after Close,", func() error { return k.Accept(t.Context(), "quattro") })(); !errors.Is(err, ErrClosed) {
			t.Fatalf("Accept returned %v after Close, want ErrClosed", err)
		}
	}
	s.check([]string{"margherita", "funghi"}, []string{"calzone", "marinara", "quattro"}, left)
}

func TestTimeIsUp(t *testing.T) {
	s := newStove(t)
	k := Open(5, s.cook)
	accept(t, k, "margherita", "funghi", "calzone", "marinara")
	const limit = 200 * time.Millisecond
	start := time.Now()
	closed := later(t, "Close, with a limit of 0.2 seconds,", func() []string { return k.Close(limit) })
	s.finish(1)
	left := closed()
	if took := time.Since(start); took < limit {
		t.Errorf("Close returned after %v with work left, and the limit was %v", took, limit)
	}
	if want := []string{"funghi", "calzone", "marinara"}; !slices.Equal(left, want) {
		t.Errorf("one of four orders was finished in time, and Close returned %v, want %v", left, want)
	}
	s.waitStarted(2)
	time.Sleep(moment)
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.started) != 2 {
		t.Errorf("the cook got %v, want only two of them: the time was up during the second", s.started)
	}
}

// The time is up when the pizza is nearly done, and the cook finishes it all the same.
func TestFinishedJustAfterTheLimit(t *testing.T) {
	for _, limit := range []time.Duration{0, moment} {
		s := newStove(t)
		k := Open(5, func(ctx context.Context, order string) error {
			s.cook(ctx, order)
			return nil
		})
		accept(t, k, "margherita")
		s.waitStarted(1)
		accept(t, k, "funghi", "calzone")
		left := later(t, fmt.Sprintf("Close, with a limit of %v,", limit), func() []string { return k.Close(limit) })()
		if want := []string{"funghi", "calzone"}; !slices.Equal(left, want) {
			t.Errorf("limit %v: the cook returned nil for margherita, and never got the other two. Close returned %v, want %v", limit, left, want)
		}
	}
}

// All places are taken, and two more customers wait for one. They have no promise yet.
func TestCustomersWaitForAPlace(t *testing.T) {
	for _, limit := range []time.Duration{100 * time.Millisecond, time.Hour} {
		s := newStove(t)
		k := Open(2, s.cook)
		accept(t, k, "margherita")
		s.waitStarted(1)
		accept(t, k, "funghi", "calzone")
		waiting := []string{"marinara", "quattro"}
		var answers []func() error
		for _, order := range waiting {
			answers = append(answers, later(t, "Accept, waiting for a place when the shop closed,", func() error { return k.Accept(context.Background(), order) }))
		}
		time.Sleep(moment)
		closed := later(t, fmt.Sprintf("Close with a limit of %v, while customers waited for a place,", limit), func() []string { return k.Close(limit) })

		accepted, refused := []string{"margherita", "funghi", "calzone"}, []string(nil)
		if limit == time.Hour {
			time.Sleep(moment)
			go func() {
				for { // as many as there are
					select {
					case s.done <- struct{}{}:
					case <-t.Context().Done():
						return
					}
				}
			}()
		}
		left := closed()
		for i, answer := range answers {
			switch err := answer(); {
			case err == nil:
				accepted = append(accepted, waiting[i])
			case errors.Is(err, ErrClosed):
				refused = append(refused, waiting[i])
			default:
				t.Errorf("%s waited for a place when the shop closed, and Accept returned %v, want nil or ErrClosed", waiting[i], err)
			}
		}
		s.check(accepted, refused, left)
		if limit == time.Hour && len(left) != 0 {
			t.Errorf("there was time for everything, and Close returned %v, want nothing", left)
		}
	}
}

// The cook has not finished anything yet, and Close has an hour. Those who wait for a place
// still hear it at once.
func TestWaitingCustomersHearItAtOnce(t *testing.T) {
	s := newStove(t)
	k := Open(1, s.cook)
	accept(t, k, "margherita")
	s.waitStarted(1)
	accept(t, k, "funghi")
	answer := later(t, "Accept, waiting for a place when the shop closed, with the cook still at work,", func() error { return k.Accept(context.Background(), "calzone") })
	time.Sleep(moment)
	closed := later(t, "Close", func() []string { return k.Close(time.Hour) })
	if err := answer(); !errors.Is(err, ErrClosed) {
		t.Errorf("a customer waited for a place when the shop closed, and Accept returned %v, want ErrClosed", err)
	}
	s.finish(2)
	s.check([]string{"margherita", "funghi"}, []string{"calzone"}, closed())
}

// Somebody can give up at the very moment in which a place becomes free.
func TestNoPlaceIsLost(t *testing.T) {
	k := Open(2, func(context.Context, string) error { return nil })
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	for range 50 {
		later(t, "Accept, for a customer who has left,", func() error { return k.Accept(gone, "calzone") })()
	}
	ctx, cancel := context.WithTimeout(t.Context(), long)
	defer cancel()
	if err := k.Accept(ctx, "margherita"); err != nil {
		t.Errorf("50 customers came and had already left again. The cook has nothing to do, and Accept for the next one returned %v after %v, want nil", err, long)
	}
	k.Close(long)
}

func TestNoGoroutineAfterTheLimit(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		k := Open(3, newStove(t).cook)
		accept(t, k, "margherita", "funghi")
		later(t, "Close, with a limit of 1ms,", func() []string { return k.Close(time.Millisecond) })()
	}
	for start := time.Now(); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
		if time.Since(start) > long {
			t.Fatalf("20 shops were closed with work left, and there are %d goroutines more than before", runtime.NumGoroutine()-before)
		}
	}
}

func TestCustomerGivesUp(t *testing.T) {
	s := newStove(t)
	k := Open(1, s.cook)
	accept(t, k, "margherita")
	s.waitStarted(1)
	accept(t, k, "funghi")
	patient := later(t, "Accept", func() error { return k.Accept(context.Background(), "calzone") })
	time.Sleep(moment)
	ctx, cancel := context.WithTimeout(t.Context(), moment)
	defer cancel()
	err := later(t, "Accept, after its ctx had ended,", func() error { return k.Accept(ctx, "marinara") })()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a customer waited for a place until his ctx ended, and Accept returned %v, want the error of ctx", err)
	}
	s.finish(1)
	if err := patient(); err != nil {
		t.Errorf("a place was free again, and Accept returned %v, want nil", err)
	}
	closed := later(t, "Close", func() []string { return k.Close(time.Hour) })
	s.finish(2)
	s.check([]string{"margherita", "funghi", "calzone"}, []string{"marinara"}, closed())
}

func TestCloseTwice(t *testing.T) {
	s := newStove(t)
	k := Open(5, s.cook)
	accept(t, k, "margherita", "funghi")
	s.waitStarted(1)
	const limit = 150 * time.Millisecond
	start := time.Now()
	first := later(t, "Close, with a limit of 0.15 seconds,", func() []string { return k.Close(limit) })
	time.Sleep(moment)
	second := later(t, "a second Close, during the first with 0.15 seconds,", func() []string { return k.Close(time.Hour) })
	third := later(t, "a third Close", func() []string { return k.Close(time.Millisecond) })
	want := []string{"margherita", "funghi"}
	got := [][]string{third(), second(), first()}
	if took := time.Since(start); took < limit {
		t.Errorf("Close was over after %v, want %v: the first call decides", took, limit)
	}
	got = append(got, later(t, "Close, after another one was over,", func() []string { return k.Close(time.Hour) })())
	for i, left := range got {
		if !slices.Equal(left, want) {
			t.Errorf("four calls of Close: call %d of them returned %v, want %v each time", i+1, left, want)
		}
	}
}

// lastMinute is the ctx of a customer who orders in the last minute: just when Accept looks
// at it, the shop closes.
type lastMinute struct {
	context.Context
	once  sync.Once
	close func()
}

func (c *lastMinute) Done() <-chan struct{} {
	c.once.Do(c.close)
	return c.Context.Done()
}

func TestShopClosesDuringAccept(t *testing.T) {
	for range 40 {
		s := newStove(t)
		close(s.done) // every pizza is finished at once
		k := Open(3, s.cook)
		accept(t, k, "margherita")
		var closed func() []string
		ctx := &lastMinute{Context: context.Background(), close: func() {
			over := make(chan struct{})
			closed = later(t, "Close, called during an Accept,", func() []string { defer close(over); return k.Close(time.Hour) })
			select {
			case <-over:
			case <-time.After(5 * time.Millisecond): // Close may wait for this Accept
			}
		}}
		accepted, refused := []string{"margherita"}, []string(nil)
		if err := later(t, "Accept, while the shop closed,", func() error { return k.Accept(ctx, "funghi") })(); err == nil {
			accepted = append(accepted, "funghi")
		} else {
			refused = append(refused, "funghi")
		}
		if closed == nil {
			return // this Accept did not look at its ctx
		}
		s.check(accepted, refused, closed())
		if t.Failed() {
			return
		}
	}
}

// Customers order while somebody closes the shop. What happens first is up to luck, so
// there are many rounds.
func TestOrdersWhileClosing(t *testing.T) {
	before := runtime.NumGoroutine()
	for round := range 300 {
		s := newStove(t)
		close(s.done) // every pizza is finished at once
		k := Open(2, s.cook)
		var mu sync.Mutex
		var accepted, refused []string
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				for n := range 4 {
					order := fmt.Sprintf("order %d of customer %d", n, i)
					err := k.Accept(context.Background(), order)
					mu.Lock()
					if err == nil {
						accepted = append(accepted, order)
					} else {
						refused = append(refused, order)
					}
					mu.Unlock()
				}
			})
		}
		var left []string
		wg.Go(func() {
			for range round % 20 {
				runtime.Gosched()
			}
			left = k.Close(time.Hour)
		})
		later(t, "Accept or Close, with 8 customers and one Close at the same time,", func() bool { wg.Wait(); return true })()
		s.check(accepted, refused, left)
		if t.Failed() {
			return
		}
	}
	for start := time.Now(); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
		if time.Since(start) > long {
			t.Fatalf("300 shops were closed, and there are %d goroutines more than before", runtime.NumGoroutine()-before)
		}
	}
}
