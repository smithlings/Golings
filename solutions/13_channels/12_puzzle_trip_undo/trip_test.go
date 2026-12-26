package tripundo

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

var (
	errFull   = errors.New("no room left")
	errClosed = errors.New("the office is closed")
	errBroken = errors.New("the line is dead")
)

type tripNumber struct{}

var names = []string{"flight", "hotel", "car", "museum", "dinner"}

// trip has five steps, and notes what happens to them.
type trip struct {
	steps  []Step
	log    []string         // "flight", "hotel", "undo flight"
	no     map[string]error // what Do of a step returns
	stuck  map[string]error // what Undo of a step returns
	hangs  map[string]bool  // Undo of these waits until its ctx is over
	leave  string           // the customer leaves during Do of this step
	early  bool             // the customer has left before the first step
	cancel context.CancelFunc
	bad    []string // the calls with a ctx without the trip number
	over   []string // the calls of Undo with a ctx that was over already
}

func newTrip() *trip {
	tr := &trip{no: map[string]error{}, stuck: map[string]error{}, hangs: map[string]bool{}}
	for _, name := range names {
		tr.steps = append(tr.steps, Step{
			Name: name,
			Do: func(ctx context.Context) error {
				tr.log = append(tr.log, name)
				tr.look(ctx, name)
				if name == tr.leave {
					tr.cancel()
				}
				return tr.no[name]
			},
			Undo: func(ctx context.Context) error {
				tr.log = append(tr.log, "undo "+name)
				tr.look(ctx, "undo "+name)
				if err := ctx.Err(); err != nil {
					tr.over = append(tr.over, "undo "+name)
					return err // like every real client: nothing is sent
				}
				if tr.hangs[name] {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(time.Hour):
						return errors.New("nobody stopped this Undo for an hour")
					}
				}
				return tr.stuck[name]
			},
		})
	}
	return tr
}

func (tr *trip) look(ctx context.Context, call string) {
	if ctx.Value(tripNumber{}) != 4711 {
		tr.bad = append(tr.bad, call)
	}
}

// book calls Book, and looks first at what every Undo needs.
func (tr *trip) book(t *testing.T, story string) error {
	t.Helper()
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), tripNumber{}, 4711))
	defer cancel()
	tr.cancel = cancel
	if tr.early {
		cancel()
	}
	err := Book(ctx, tr.steps)
	if len(tr.over) > 0 {
		t.Fatalf("%s: the ctx was over before these calls began, so the company never heard of them: %q", story, tr.over)
	}
	if len(tr.bad) > 0 {
		t.Errorf("%s: these calls got a ctx without the trip number: %q", story, tr.bad)
	}
	return err
}

func (tr *trip) wantLog(t *testing.T, story, want string) {
	t.Helper()
	if got := strings.Join(tr.log, ", "); got != want {
		t.Errorf("%s:\n got the calls %s\nwant the calls %s", story, got, want)
	}
}

// wantError checks which errors err wraps, and that it names these steps and none that was undone.
func (tr *trip) wantError(t *testing.T, story string, err error, named []string, wrapped ...error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: Book returned nil", story)
	}
	for _, want := range wrapped {
		if !errors.Is(err, want) {
			t.Errorf("%s: Book returned %q, and it does not wrap %q", story, err, want)
		}
	}
	for _, name := range names {
		if got, want := strings.Contains(err.Error(), name), slices.Contains(named, name); got && !want && slices.Contains(tr.log, "undo "+name) {
			t.Errorf("%s: the error %q names the %s, which was undone", story, err, name)
		} else if want && !got {
			t.Errorf("%s: the error %q does not name the %s", story, err, name)
		}
	}
}

func TestAllBooked(t *testing.T) {
	tr := newTrip()
	if err := tr.book(t, "every step is fine"); err != nil {
		t.Errorf("every step is fine: Book returned %v", err)
	}
	tr.wantLog(t, "every step is fine", "flight, hotel, car, museum, dinner")
}

func TestOneSaysNo(t *testing.T) {
	for i, name := range names {
		tr := newTrip()
		tr.no[name] = errFull
		story := "the " + name + " says no"
		tr.wantError(t, story, tr.book(t, story), []string{name}, errFull)
		calls := slices.Clone(names[:i+1])
		for _, done := range slices.Backward(names[:i]) {
			calls = append(calls, "undo "+done)
		}
		tr.wantLog(t, story, strings.Join(calls, ", "))
	}
}

func TestUndoFails(t *testing.T) {
	tr := newTrip()
	tr.no["museum"] = errFull
	tr.stuck["car"] = errClosed
	tr.stuck["flight"] = errBroken
	story := "the museum says no, and the car and the flight cannot be undone"
	tr.wantError(t, story, tr.book(t, story), []string{"museum", "car", "flight"}, errFull, errClosed, errBroken)
	tr.wantLog(t, story, "flight, hotel, car, museum, undo car, undo hotel, undo flight")
}

func TestCustomerLeaves(t *testing.T) {
	// The car company does not notice, and books.
	tr := newTrip()
	tr.leave = "car"
	story := "the customer leaves while the car is being booked"
	tr.wantError(t, story, tr.book(t, story), nil, context.Canceled)
	tr.wantLog(t, story, "flight, hotel, car, undo car, undo hotel, undo flight")

	// The car company notices.
	tr = newTrip()
	tr.leave = "car"
	tr.no["car"] = fmt.Errorf("request stopped: %w", context.Canceled)
	story = "the customer leaves, and the car company says so"
	tr.wantError(t, story, tr.book(t, story), []string{"car"}, context.Canceled)
	tr.wantLog(t, story, "flight, hotel, car, undo hotel, undo flight")

	// The car company does not notice, and has no car.
	tr = newTrip()
	tr.leave = "car"
	tr.no["car"] = errFull
	story = "the customer leaves, and the car company has no car"
	tr.wantError(t, story, tr.book(t, story), []string{"car"}, errFull)
	tr.wantLog(t, story, "flight, hotel, car, undo hotel, undo flight")

	tr = newTrip()
	tr.leave = "dinner"
	if err := tr.book(t, "the customer leaves during the last step"); err != nil {
		t.Errorf("the customer leaves during the last step, and it is booked: Book returned %v, want nil", err)
	}
	tr.wantLog(t, "the customer leaves during the last step, and it is booked", "flight, hotel, car, museum, dinner")

	tr = newTrip()
	tr.early = true
	story = "the customer has left before the first step"
	tr.wantError(t, story, tr.book(t, story), nil, context.Canceled)
	tr.wantLog(t, story, "")
}

// The office gives each page a minute.
func TestPageIsTooOld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		undone := false
		err := Book(ctx, []Step{
			{"flight", func(context.Context) error { time.Sleep(2 * time.Minute); return nil }, func(ctx context.Context) error { undone = true; return ctx.Err() }},
			{"hotel", func(context.Context) error { t.Error("the page is over, and the hotel was called"); return nil }, nil},
		})
		if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || !undone {
			t.Errorf("the time of ctx is up after the flight: Book returned %q, undone %t; want an error that wraps %q, and the flight undone", err, undone, context.DeadlineExceeded)
		}
	})
}

// The answer comes after the minute, and it is still the reason.
func TestNoRoomOnAnOldPage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		err := Book(ctx, []Step{{"flight", func(context.Context) error { time.Sleep(2 * time.Minute); return errFull }, nil}})
		if !errors.Is(err, errFull) {
			t.Errorf("after two minutes the flight has no room, and the time of ctx is up: Book returned %q, want an error that wraps %q", err, errFull)
		}
	})
}

// Undoing works the same way when it is the customer who ends the trip.
func TestCustomerLeavesAndUndoFails(t *testing.T) {
	tr := newTrip()
	tr.leave = "car"
	tr.stuck["hotel"] = errClosed
	story := "the customer leaves while the car is being booked, and the hotel cannot be undone"
	tr.wantError(t, story, tr.book(t, story), []string{"hotel"}, context.Canceled, errClosed)
	tr.wantLog(t, story, "flight, hotel, car, undo car, undo hotel, undo flight")

	tr = newTrip()
	tr.leave = "car"
	tr.no["car"] = fmt.Errorf("request stopped: %w", context.Canceled)
	tr.stuck["hotel"] = errClosed
	story = "the customer leaves, the car company says so, and the hotel cannot be undone"
	tr.wantError(t, story, tr.book(t, story), []string{"car", "hotel"}, context.Canceled, errClosed)
}

func TestUndoHangs(t *testing.T) {
	for _, leave := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			tr := newTrip()
			tr.hangs["car"], tr.hangs["hotel"] = true, true
			story, named, reason := "the museum says no, and undoing the car and the hotel hangs", []string{"museum", "car", "hotel"}, errFull
			if leave {
				tr.leave = "museum"
				story, named, reason = "the customer leaves during the museum, and undoing the car and the hotel hangs", []string{"car", "hotel"}, context.Canceled
			} else {
				tr.no["museum"] = errFull
			}
			start := time.Now()
			err := tr.book(t, story)
			if took := time.Since(start); took != 20*time.Second {
				t.Errorf("%s: Book took %v, want 10 seconds for each of the two", story, took)
			}
			tr.wantError(t, story, err, named, reason, context.DeadlineExceeded)
			if log := strings.Join(tr.log, ", "); !strings.HasSuffix(log, "undo car, undo hotel, undo flight") {
				t.Errorf("%s: got the calls %s, want undo car, undo hotel, undo flight at the end", story, log)
			}
		})
	}
}
