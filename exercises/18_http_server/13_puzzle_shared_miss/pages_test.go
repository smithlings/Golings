package timetable

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// office is the head office. It needs three seconds for a page, and a moment to stop
// when nobody wants it any more.
type office struct {
	asked atomic.Int32
	fail  func(n int32) error // what goes wrong the n-th time, may be nil
}

func (o *office) fetch(ctx context.Context, path string) (string, error) {
	n := o.asked.Add(1)
	select {
	case <-time.After(3 * time.Second):
	case <-ctx.Done():
		time.Sleep(10 * time.Millisecond)
		return "", fmt.Errorf("fetch %s: %w", path, ctx.Err())
	}
	if o.fail != nil {
		if err := o.fail(n); err != nil {
			return "", err
		}
	}
	return "page " + path, nil
}

func (o *office) wantAsked(t *testing.T, want int32, when string) {
	t.Helper()
	if n := o.asked.Load(); n != want {
		t.Errorf("%s: the head office was asked %d times, want %d", when, n, want)
	}
}

// answer is what one visitor got, and how long after the start of the test.
type answer struct {
	body string
	err  error
	at   time.Duration
}

// visit sends n visitors at once. Call the result to wait for their answers.
func visit(c *Cache, ctx context.Context, n int, path string) func() []answer {
	start := time.Now()
	all := make([]answer, n)
	var wg sync.WaitGroup
	for i := range all {
		wg.Go(func() {
			body, err := c.Get(ctx, path)
			all[i] = answer{body, err, time.Since(start)}
		})
	}
	return func() []answer { wg.Wait(); return all }
}

func wantPages(t *testing.T, when string, all []answer, path string) {
	t.Helper()
	bad := 0
	var first answer
	for _, a := range all {
		if a.err != nil || a.body != "page "+path {
			if bad == 0 {
				first = a
			}
			bad++
		}
	}
	if bad > 0 {
		t.Errorf("%s: %d of %d visitors did not get %s; the first of them got %q and the error %v", when, bad, len(all), path, first.body, first.err)
	}
}

func TestPageIsKept(t *testing.T) {
	asked := map[string]int{}
	c := New(func(_ context.Context, path string) (string, error) {
		asked[path]++
		if path == "/empty" {
			return "", nil
		}
		return "page " + path, nil
	})
	wantPages(t, "one visitor", visit(c, t.Context(), 1, "/oslo")(), "/oslo")
	wantPages(t, "the next visitor", visit(c, t.Context(), 1, "/oslo")(), "/oslo")
	wantPages(t, "another page", visit(c, t.Context(), 1, "/kiel")(), "/kiel")
	for range 2 {
		if body, err := c.Get(t.Context(), "/empty"); body != "" || err != nil {
			t.Errorf("a page without text: Get returned %q and the error %v, want an empty page", body, err)
		}
	}
	for _, path := range []string{"/oslo", "/empty"} {
		if asked[path] != 1 {
			t.Errorf("two visitors wanted %s, one after the other: the head office was asked %d times, want once", path, asked[path])
		}
	}
}

// The next test uses channels and the real clock. A visitor who waits for a lock
// would stop the clock of synctest.
func TestNobodyIsHeldUp(t *testing.T) {
	if msg := heldUp(); msg != "" {
		t.Error(msg)
	}
}

// heldUp keeps the fetch of one page waiting and looks at two other visitors. It
// is asked once: the tests below need its answer too.
var heldUp = sync.OnceValue(func() string {
	const long = 5 * time.Second
	before := runtime.NumGoroutine()
	quick := New(func(context.Context, string) (string, error) { return "page", nil })
	quick.Get(context.Background(), "/oslo")
	for end := time.Now().Add(time.Second); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			return "a page was fetched, nobody waits, and a goroutine of the Cache is still there. The tests cannot work with one that stays"
		}
	}

	release, started := make(chan struct{}), make(chan struct{}, 10)
	defer close(release)
	c := New(func(_ context.Context, path string) (string, error) {
		if path == "/oslo" {
			started <- struct{}{}
			<-release
		}
		return "page " + path, nil
	})
	go c.Get(context.Background(), "/oslo")
	<-started

	other := make(chan struct{})
	go func() { c.Get(context.Background(), "/kiel"); close(other) }()
	select {
	case <-other:
	case <-time.After(long):
		return "the page /oslo was on its way, and a visitor who wanted /kiel had to wait for it"
	}

	ctx, cancel := context.WithCancel(context.Background())
	left := make(chan error, 1)
	go func() { _, err := c.Get(ctx, "/oslo"); left <- err }()
	cancel()
	select {
	case err := <-left:
		if !errors.Is(err, context.Canceled) {
			return fmt.Sprintf("a visitor left while /oslo was on its way, and Get returned %v, want the error of his ctx", err)
		}
	case <-time.After(long):
		return "a visitor left while /oslo was on its way, and Get still did not return"
	}
	return ""
})

// crowd is a test with many visitors, on the clock of synctest.
func crowd(t *testing.T, f func(t *testing.T, o *office, c *Cache)) {
	t.Helper()
	if heldUp() != "" {
		t.Skip("TestNobodyIsHeldUp comes first")
	}
	synctest.Test(t, func(t *testing.T) {
		o := &office{}
		f(t, o, New(o.fetch))
	})
}

func TestHundredVisitors(t *testing.T) {
	crowd(t, func(t *testing.T, o *office, c *Cache) {
		oslo := visit(c, t.Context(), 100, "/oslo")
		kiel := visit(c, t.Context(), 100, "/kiel")
		wantPages(t, "100 visitors at once", oslo(), "/oslo")
		wantPages(t, "100 visitors at once", kiel(), "/kiel")
		o.wantAsked(t, 2, "100 visitors at once for each of two pages")
	})
}

func TestVisitorLeaves(t *testing.T) {
	for _, who := range []string{"the first visitor", "a later visitor"} {
		crowd(t, func(t *testing.T, o *office, c *Cache) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			var leaver, others func() []answer
			if who == "the first visitor" {
				leaver = visit(c, ctx, 1, "/oslo")
				synctest.Wait()
				others = visit(c, t.Context(), 99, "/oslo")
			} else {
				others = visit(c, t.Context(), 99, "/oslo")
				synctest.Wait()
				leaver = visit(c, ctx, 1, "/oslo")
			}
			got := leaver()[0]
			if !errors.Is(got.err, context.DeadlineExceeded) {
				t.Errorf("%s left, and Get returned %q and the error %v, want the error of his ctx", who, got.body, got.err)
			}
			if got.at != time.Second {
				t.Errorf("%s left after 1s, and Get returned after %v", who, got.at)
			}
			wantPages(t, who+" left", others(), "/oslo")
			o.wantAsked(t, 1, who+" left")
		})
	}
}

func TestEverybodyLeaves(t *testing.T) {
	for _, when := range []string{"at the same moment", "just after that"} {
		crowd(t, func(t *testing.T, o *office, c *Cache) {
			ctx, cancel := context.WithCancel(t.Context())
			all := visit(c, ctx, 3, "/oslo")
			time.Sleep(time.Second)
			cancel()
			if when == "just after that" {
				synctest.Wait() // until all three are gone
			}
			newcomer := visit(c, t.Context(), 1, "/oslo")
			time.Sleep(time.Second)
			late := visit(c, t.Context(), 1, "/oslo")
			for _, a := range all() {
				if !errors.Is(a.err, context.Canceled) {
					t.Errorf("a visitor left, and Get returned the error %v, want the error of his ctx", a.err)
				}
			}
			wantPages(t, "three visitors left, and a new one came "+when, newcomer(), "/oslo")
			wantPages(t, "and one more a second later", late(), "/oslo")
			if n := o.asked.Load(); n > 2 {
				t.Errorf("three visitors left, a new one came %s, and one more a second later: the head office was asked %d times, want at most 2", when, n)
			}
		})
	}
}

func TestFailureIsNotKept(t *testing.T) {
	crowd(t, func(t *testing.T, o *office, c *Cache) {
		down := errors.New("head office is closed")
		o.fail = func(n int32) error {
			if n == 1 {
				return down
			}
			return nil
		}
		for _, a := range visit(c, t.Context(), 100, "/oslo")() {
			if !errors.Is(a.err, down) {
				t.Fatalf("the fetch failed with %q, and a visitor who waited for it got %q and the error %v", down, a.body, a.err)
			}
		}
		o.wantAsked(t, 1, "100 visitors at once, and the fetch failed")
		wantPages(t, "the next visitor after a failed fetch", visit(c, t.Context(), 1, "/oslo")(), "/oslo")
		o.wantAsked(t, 2, "one more visitor after a failed fetch")
	})
}

func TestFetchPanics(t *testing.T) {
	crowd(t, func(t *testing.T, o *office, c *Cache) {
		o.fail = func(n int32) error {
			if n == 1 {
				panic("the head office sent a page without a date")
			}
			return nil
		}
		for _, a := range visit(c, t.Context(), 10, "/oslo")() {
			if a.err == nil {
				t.Fatalf("the fetch panicked, and a visitor who waited for it got %q and no error", a.body)
			}
		}
		wantPages(t, "the next visitor after a panic", visit(c, t.Context(), 1, "/oslo")(), "/oslo")
	})
}

func TestFetchPanicsWhenNobodyWaits(t *testing.T) {
	crowd(t, func(t *testing.T, o *office, c *Cache) {
		c = New(func(context.Context, string) (string, error) {
			time.Sleep(3 * time.Second)
			panic("the head office sent a page without a date")
		})
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if got := visit(c, ctx, 1, "/oslo")()[0]; !errors.Is(got.err, context.DeadlineExceeded) {
			t.Errorf("the only visitor left, and Get returned the error %v, want the error of his ctx", got.err)
		}
		time.Sleep(5 * time.Second)
	})
}

func TestServeHTTP(t *testing.T) {
	c := New(func(_ context.Context, path string) (string, error) {
		if path == "/oslo" {
			return "page /oslo", nil
		}
		return "", errors.New("no such ferry")
	})
	for path, want := range map[string]int{"/oslo": http.StatusOK, "/bern": http.StatusBadGateway} {
		w := httptest.NewRecorder()
		c.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("GET %s answered %d, want %d", path, w.Code, want)
		}
	}
}

// Here visitors arrive at the very moment in which a fetch ends.
func TestFetchEndsWhileVisitorsArrive(t *testing.T) {
	if heldUp() != "" {
		t.Skip("TestNobodyIsHeldUp comes first")
	}
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(max(4, runtime.GOMAXPROCS(0))))
	const pages, visitors = 5000, 4
	var asked atomic.Int32
	c := New(func(context.Context, string) (string, error) { asked.Add(1); return "page", nil })
	var all sync.WaitGroup
	for range visitors {
		all.Go(func() {
			for i := range pages {
				c.Get(context.Background(), fmt.Sprint("/", i))
			}
		})
	}
	all.Wait()
	if n := asked.Load(); n != pages {
		t.Errorf("%d visitors read the same %d pages, and the head office was asked %d times, want %d", visitors, pages, n, pages)
	}

	// Every fetch fails now, and a visitor comes back as soon as he hears of it.
	asked.Store(0)
	// Others read a page that is kept all the time, so that a lock is seldom free.
	c = New(func(_ context.Context, path string) (string, error) {
		if path == "/kiel" {
			return "page", nil
		}
		return "", fmt.Errorf("failure %d", asked.Add(1))
	})
	var stop atomic.Bool
	defer all.Wait()
	defer stop.Store(true)
	for range visitors {
		all.Go(func() {
			for !stop.Load() {
				c.Get(context.Background(), "/kiel")
			}
		})
	}
	for i := range pages {
		want := fmt.Sprint("failure ", i+1)
		if _, err := c.Get(context.Background(), "/oslo"); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("a visitor came back at once after a failed fetch and got the error %v, want the one of a new fetch, %q", err, want)
		}
	}
}
