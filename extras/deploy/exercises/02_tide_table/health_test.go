package tides

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const stuckAfter = 30 * time.Second

// Inside synctest the clock of the test runs only when everybody waits, so nothing here takes real time.

// database is what ping asks.
type database struct {
	mu    sync.Mutex
	state string // "", "away" or "silent"
	asked int
}

const secret = "tides-db-3.internal"

func (d *database) set(state string) { d.mu.Lock(); defer d.mu.Unlock(); d.state = state }

func (d *database) count() int { d.mu.Lock(); defer d.mu.Unlock(); return d.asked }

func (d *database) ping(ctx context.Context) error {
	d.mu.Lock()
	d.asked++
	state := d.state
	d.mu.Unlock()
	switch state {
	case "away":
		return errors.New("dial " + secret + ": connection refused")
	case "silent":
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Hour):
			return errors.New("the database has been silent for an hour")
		}
	}
	return nil
}

type question struct {
	t    *testing.T
	h    *Health
	when string
}

func (q question) ask(name string, handler http.HandlerFunc, want int) {
	q.t.Helper()
	res := httptest.NewRecorder()
	begin := time.Now()
	handler(res, httptest.NewRequestWithContext(q.t.Context(), http.MethodGet, "/", nil))
	text := strings.TrimSpace(res.Body.String())
	if want != 0 && res.Code != want {
		q.t.Errorf("%s, %s answers %d %q, want %d", q.when, name, res.Code, text, want)
	}
	if res.Code == http.StatusServiceUnavailable && (text == "" || len(text) > 60) {
		q.t.Errorf("%s, %s answers 503 with the text %q, want a word or two that say what is wrong", q.when, name, text)
	}
	if strings.Contains(text, secret) {
		q.t.Errorf("%s, %s tells everybody the text of the error: %q", q.when, name, text)
	}
	if took := time.Since(begin); took > time.Second {
		q.t.Errorf("%s, %s took %v for its answer, want a second at most", q.when, name, took)
	}
}

func (q question) expect(live, ready int) {
	q.t.Helper()
	q.ask("Live", q.h.Live, live)
	q.ask("Ready", q.h.Ready, ready)
}

// goesRound lets the worker go round for that long.
func goesRound(h *Health, d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); {
		time.Sleep(10 * time.Second)
		h.Beat()
	}
}

func TestOneLife(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := &database{}
		h := NewHealth(db.ping, stuckAfter)
		at := func(when string) question { return question{t, h, when} }
		set := func(state string) { db.set(state); time.Sleep(time.Second) }

		at("right after the start").expect(200, 503)
		time.Sleep(2 * time.Minute)
		at("after two minutes of reading the table").expect(200, 503)
		h.Started()
		at("when the table is read").expect(200, 200)
		goesRound(h, 5*time.Minute)
		at("after five minutes of work").expect(200, 200)

		set("away")
		at("while the database is away").expect(200, 503)
		goesRound(h, 2*time.Minute)
		at("after two minutes without the database").expect(200, 503)
		set("silent")
		at("while the database keeps silent").expect(200, 503)
		set("")
		at("when the database is back").expect(200, 200)

		h.Stopping()
		at("when the program stops").expect(200, 503)
		time.Sleep(5 * time.Minute)
		at("while the program finishes its work, without a worker").expect(200, 503)
	})
}

func TestStuckWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHealth((&database{}).ping, stuckAfter)
		time.Sleep(time.Hour)
		h.Started()
		time.Sleep(stuckAfter - time.Millisecond)
		question{t, h, "just before the first round is late"}.expect(200, 200)
		time.Sleep(2 * time.Millisecond)
		question{t, h, "when the first round never came"}.expect(503, 0)
		h.Beat()
		question{t, h, "when the worker goes on after all"}.expect(200, 200)
		time.Sleep(stuckAfter - time.Millisecond)
		question{t, h, "just before the worker is late"}.expect(200, 200)
		time.Sleep(2 * time.Millisecond)
		question{t, h, "when the worker is stuck"}.expect(503, 0)
	})
}

// The signal can come while the table is still being read.
func TestStoppedWhileStarting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHealth((&database{}).ping, stuckAfter)
		h.Stopping()
		question{t, h, "when the program stops before the table is read"}.expect(200, 503)
		h.Started()
		h.Beat()
		question{t, h, "when the table is read after Stopping"}.expect(200, 503)
	})
}

func TestLiveDoesNotAskTheDatabase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := &database{}
		h := NewHealth(db.ping, stuckAfter)
		h.Started()
		for range 3 {
			question{t, h, "all is well"}.ask("Live", h.Live, 200)
		}
		if n := db.count(); n != 0 {
			t.Errorf("Live was asked three times, and the database %d times, want never", n)
		}
	})
}

// Whoever holds a lock while the database is silent holds up /livez too. This test runs on the real clock, because the one of
// synctest stands still while somebody waits for a sync.Mutex.
func TestSilentDatabaseHoldsUpNobody(t *testing.T) {
	const patience = 5 * time.Second
	asked, release := make(chan struct{}, 9), make(chan struct{})
	h := NewHealth(func(context.Context) error {
		asked <- struct{}{}
		<-release
		return errors.New("the database is away")
	}, time.Hour)
	defer close(release) // ends every ping, also when the test has failed
	h.Started()
	for range 3 {
		go h.Ready(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	}
	select {
	case <-asked:
	case <-time.After(patience):
		t.Fatal("Ready does not ask the database")
	}
	for _, other := range []struct {
		name string
		call func()
	}{
		{"Live", func() { h.Live(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil)) }},
		{"Beat", h.Beat},
		{"Stopping", h.Stopping},
	} {
		back := make(chan struct{})
		go func() { other.call(); close(back) }()
		select {
		case <-back:
		case <-time.After(patience):
			t.Fatalf("Ready waits for a silent database, and %s was not back after %v", other.name, patience)
		}
	}
}

// Everything happens at the same time, for the race detector.
func TestAtTheSameTime(t *testing.T) {
	h := NewHealth((&database{}).ping, time.Minute)
	var wg sync.WaitGroup
	for _, f := range []func(){h.Started, h.Beat, h.Beat, h.Stopping} {
		wg.Go(f)
	}
	for range 4 {
		for _, handler := range []http.HandlerFunc{h.Live, h.Ready} {
			wg.Go(func() { handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil)) })
		}
	}
	wg.Wait()
	question{t, h, "after Stopping"}.expect(200, 503)
}
