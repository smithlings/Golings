package tour

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const (
	patience = 2 * time.Second
	never    = -1 * time.Second
)

var (
	errMain  = errors.New("main: status 503")
	errSpare = errors.New("spare: connection refused")
)

// mirror is a server that answers after some time, with a tour or an error.
type mirror struct {
	name  string
	takes time.Duration
	err   error
	deaf  bool // it does not react when ctx ends

	mu     sync.Mutex
	asked  []time.Duration // when, counted from the call of Load
	ctxErr error           // why its request was cancelled, if it was
}

func (m *mirror) start(begin time.Time) Mirror {
	return func(ctx context.Context) (string, error) {
		m.mu.Lock()
		m.asked = append(m.asked, time.Since(begin))
		m.mu.Unlock()
		done := ctx.Done()
		if m.deaf {
			done = nil
		}
		select {
		case <-done:
			m.mu.Lock()
			m.ctxErr = ctx.Err()
			m.mu.Unlock()
			return "", ctx.Err()
		case <-time.After(m.takes):
			if m.err != nil {
				return "", m.err
			}
			return "tour from " + m.name, nil
		}
	}
}

// times returns when m was asked so far.
func (m *mirror) times() []time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.asked)
}

// load calls Load and checks when it returns and when the spare mirror is asked.
func load(t *testing.T, main, spare *mirror, returnsAfter, spareAskedAfter time.Duration) (string, error) {
	t.Helper()
	return loadUntil(t, t.Context(), main, spare, returnsAfter, spareAskedAfter)
}

func loadUntil(t *testing.T, ctx context.Context, main, spare *mirror, returnsAfter, spareAskedAfter time.Duration) (string, error) {
	t.Helper()
	main.name, spare.name = "main", "spare"
	what := fmt.Sprintf("patience %v, %s, %s", patience, main, spare)
	before := goroutines()
	begin := time.Now()
	tour, err := Load(ctx, patience, main.start(begin), spare.start(begin))
	took := time.Since(begin)
	synctest.Wait()
	mainAsked, spareAsked := main.times(), spare.times()
	if len(mainAsked) != 1 || mainAsked[0] != 0 {
		t.Errorf("%s: main was asked after %v, want once, at once", what, mainAsked)
	}
	switch {
	case spareAskedAfter == never && len(spareAsked) > 0:
		t.Errorf("%s: spare was asked after %v, want not at all", what, spareAsked)
	case spareAskedAfter != never && (len(spareAsked) != 1 || spareAsked[0] != spareAskedAfter):
		t.Errorf("%s: spare was asked after %v, want once, after %v", what, spareAsked, spareAskedAfter)
	}
	if took != returnsAfter {
		t.Errorf("%s: Load returned %q, %v after %v, want an answer after %v", what, tour, err, took, returnsAfter)
	}

	time.Sleep(time.Hour) // now each mirror has answered, also one that nobody could stop
	synctest.Wait()
	if late := main.times()[len(mainAsked):]; len(late) > 0 {
		t.Errorf("%s: Load returned after %v, and later main was asked again, after %v", what, took, late)
	}
	if late := spare.times()[len(spareAsked):]; len(late) > 0 {
		t.Errorf("%s: Load returned after %v, and later spare was asked, after %v, although nobody needs an answer any more", what, took, late)
	}
	if n := goroutines() - before; n > 0 {
		t.Errorf("%s: an hour after Load returned, %d of its goroutines are still waiting for something", what, n)
	}
	return tour, err
}

// goroutines counts those that belong to a synctest.Test.
func goroutines() int {
	buf := make([]byte, 1<<20)
	return strings.Count(string(buf[:runtime.Stack(buf, true)]), "synctest bubble")
}

func (m *mirror) String() string {
	does := "has the tour"
	if m.err != nil {
		does = "fails"
	}
	return fmt.Sprintf("%s %s after %v", m.name, does, m.takes)
}

func wantTour(t *testing.T, tour string, err error, want string) {
	t.Helper()
	if tour != want || err != nil {
		t.Errorf("Load returned %q, %v, want %q", tour, err, want)
	}
}

func TestMainIsWell(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 500 * time.Millisecond}, &mirror{takes: 100 * time.Millisecond}
		tour, err := load(t, main, spare, 500*time.Millisecond, never)
		wantTour(t, tour, err, "tour from main")
	})
}

func TestMainIsSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: time.Minute}, &mirror{takes: time.Second}
		tour, err := load(t, main, spare, 3*time.Second, 2*time.Second)
		wantTour(t, tour, err, "tour from spare")
	})
}

func TestMainFailsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 100 * time.Millisecond, err: errMain}, &mirror{takes: time.Second}
		tour, err := load(t, main, spare, 1100*time.Millisecond, 100*time.Millisecond)
		wantTour(t, tour, err, "tour from spare")
	})
	// The spare one is slow too. Patience ends while it works.
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 100 * time.Millisecond, err: errMain}, &mirror{takes: 5 * time.Second}
		tour, err := load(t, main, spare, 5100*time.Millisecond, 100*time.Millisecond)
		wantTour(t, tour, err, "tour from spare")
	})
}

func TestMainIsSlowThenGood(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 2500 * time.Millisecond}, &mirror{takes: 10 * time.Second}
		tour, err := load(t, main, spare, 2500*time.Millisecond, 2*time.Second)
		wantTour(t, tour, err, "tour from main")
	})
}

func TestOneFailsWhileTheOtherWorks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 4 * time.Second}, &mirror{takes: time.Second, err: errSpare}
		tour, err := load(t, main, spare, 4*time.Second, 2*time.Second)
		wantTour(t, tour, err, "tour from main")
	})
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 3 * time.Second, err: errMain}, &mirror{takes: 4 * time.Second}
		tour, err := load(t, main, spare, 6*time.Second, 2*time.Second)
		wantTour(t, tour, err, "tour from spare")
	})
}

func TestBothFail(t *testing.T) {
	for _, tt := range []struct{ main, spare, spareAsked, returns time.Duration }{
		{100 * time.Millisecond, 200 * time.Millisecond, 100 * time.Millisecond, 300 * time.Millisecond},
		{3 * time.Second, 2 * time.Second, 2 * time.Second, 4 * time.Second},
		{9 * time.Second, time.Second, 2 * time.Second, 9 * time.Second},
	} {
		synctest.Test(t, func(t *testing.T) {
			main, spare := &mirror{takes: tt.main, err: errMain}, &mirror{takes: tt.spare, err: errSpare}
			tour, err := load(t, main, spare, tt.returns, tt.spareAsked)
			if !errors.Is(err, errMain) || !errors.Is(err, errSpare) {
				t.Errorf("both mirrors failed, and Load returned %q, %v, want an error that wraps %q and %q", tour, err, errMain, errSpare)
			}
		})
	}
}

func TestNobodyWaitsAnyMore(t *testing.T) {
	for _, tt := range []struct {
		what       string
		after      time.Duration // until ctx ends
		main       time.Duration
		mainErr    error
		spareAsked time.Duration
		deaf       bool
	}{
		{"while only main works", time.Second, time.Minute, nil, never, false},
		{"while both work", 3 * time.Second, time.Minute, nil, 2 * time.Second, false},
		{"after main has failed", time.Second, 100 * time.Millisecond, errMain, 100 * time.Millisecond, false},
		{"and the mirrors do not react to it", 3 * time.Second, time.Minute, nil, 2 * time.Second, true},
	} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), tt.after)
			defer cancel()
			main, spare := &mirror{takes: tt.main, err: tt.mainErr, deaf: tt.deaf}, &mirror{takes: time.Minute, deaf: tt.deaf}
			tour, err := loadUntil(t, ctx, main, spare, tt.after, tt.spareAsked)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("ctx ended %s, and Load returned %q, %v, want the error of ctx", tt.what, tour, err)
			}
		})
	}
}

func TestTheOtherOneCanStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: time.Minute}, &mirror{takes: time.Second}
		tour, _ := load(t, main, spare, 3*time.Second, 2*time.Second)
		if tour == "tour from spare" && main.ctxErr == nil {
			t.Error("the tour came from spare, and the request to main still runs after Load has returned")
		}
	})
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 2500 * time.Millisecond}, &mirror{takes: time.Minute}
		tour, _ := load(t, main, spare, 2500*time.Millisecond, 2*time.Second)
		if tour == "tour from main" && len(spare.times()) > 0 && spare.ctxErr == nil {
			t.Error("the tour came from main, and the request to spare still runs after Load has returned")
		}
	})
}

// These mirrors do not notice that ctx has ended. They answer when nobody listens.
func TestLateAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: time.Minute, deaf: true}, &mirror{takes: time.Second, deaf: true}
		tour, err := load(t, main, spare, 3*time.Second, 2*time.Second)
		wantTour(t, tour, err, "tour from spare")
	})
	synctest.Test(t, func(t *testing.T) {
		main, spare := &mirror{takes: 2500 * time.Millisecond, deaf: true}, &mirror{takes: time.Minute, err: errSpare, deaf: true}
		tour, err := load(t, main, spare, 2500*time.Millisecond, 2*time.Second)
		wantTour(t, tour, err, "tour from main")
	})
}
