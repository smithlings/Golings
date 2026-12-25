package guide_test

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	guide "github.com/smithlings/golings/solutions/29_on_your_own/01_last_searches"
)

func town() *guide.Guide {
	return guide.New([]guide.Place{{"Baker Lind", "Mill Lane"}, {"Bakery North", "Station Road"}, {"Post office", "Market Square"}})
}

var item = regexp.MustCompile(`(?s)<li>(.*?)</li>`)

// open asks for the page, with a search unless q is empty. It returns the part
// above the heading, and the items below it as a browser shows them.
func open(h http.Handler, q string) (above string, last []string, err error) {
	target := "/"
	if q != "" {
		target += "?q=" + url.QueryEscape(q)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
	if rec.Code != http.StatusOK {
		return "", nil, fmt.Errorf("GET %s: status %d, want 200", target, rec.Code)
	}
	above, below, ok := strings.Cut(rec.Body.String(), "<h2>Last searches</h2>")
	if !ok {
		return "", nil, fmt.Errorf("GET %s: the page has no <h2>Last searches</h2>:\n%s", target, rec.Body)
	}
	for _, m := range item.FindAllStringSubmatch(below, -1) {
		if strings.Contains(m[1], "<") {
			return "", nil, fmt.Errorf("GET %s: the item %q holds HTML, want only the text that was typed", target, m[1])
		}
		last = append(last, html.UnescapeString(strings.TrimSpace(m[1])))
	}
	return above, last, nil
}

func want(t *testing.T, h http.Handler, q string, items ...string) {
	t.Helper()
	_, last, err := open(h, q)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(last, items) {
		t.Errorf("last searches after q=%q:\n got %q\nwant %q", q, last, items)
	}
}

func TestLastSearches(t *testing.T) {
	g := town()
	want(t, g, "")
	want(t, g, "post", "post")
	want(t, g, "bread", "bread", "post")
	want(t, g, "", "bread", "post")
	want(t, g, "post", "post", "bread", "post")
	want(t, g, "a & b", "a & b", "post", "bread", "post")
	want(t, g, "<b>5</b>", "<b>5</b>", "a & b", "post", "bread", "post")
	want(t, g, "Lind", "Lind", "<b>5</b>", "a & b", "post", "bread")
	want(t, g, "  ", "Lind", "<b>5</b>", "a & b", "post", "bread")
	want(t, g, " Käse ", "Käse", "Lind", "<b>5</b>", "a & b", "post")
	want(t, town(), "")

	long := strings.Repeat("a very long word ", 100) + "end"
	want(t, g, long, long, "Käse", "Lind", "<b>5</b>", "a & b")
}

func TestRunsForMonths(t *testing.T) {
	g := town()
	inUse := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc >> 10
	}
	before := inUse()
	for n := range 200 {
		target := fmt.Sprintf("/?q=%d%s", n, strings.Repeat("x", 10_000))
		g.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", target, nil))
	}
	if now := inUse(); now > before+1000 {
		t.Errorf("after 200 searches of 10 KB each, the program holds %d KB more than before.\nThe page shows 5 of them, which is 50 KB", now-before)
	}
	runtime.KeepAlive(g)
}

func TestResultsStay(t *testing.T) {
	const form = `<!doctype html> <title>Town guide</title> <form><input name="q" value="%s"><button>Search</button></form>`
	g := town()
	for q, results := range map[string]string{
		"":       "",
		"bake":   " <h2>Results</h2> <ul> <li>Baker Lind, Mill Lane</li> <li>Bakery North, Station Road</li> </ul>",
		"cinema": " <h2>Results</h2> <ul> <li>Nothing found</li> </ul>",
	} {
		above, _, err := open(g, q)
		if err != nil {
			t.Fatal(err)
		}
		before := fmt.Sprintf(form, q) + results
		if got := strings.Join(strings.Fields(above), " "); !strings.HasPrefix(got, before) {
			t.Errorf("the page for q=%q has changed above the last searches:\n got %s\nwant %s", q, got, before)
		}
	}
}

// slow is a visitor whose connection takes nothing more until release is closed.
type slow struct {
	*httptest.ResponseRecorder
	once             sync.Once
	waiting, release chan struct{}
}

func (s *slow) Write(b []byte) (int, error) {
	s.once.Do(func() { close(s.waiting) })
	<-s.release
	return s.ResponseRecorder.Write(b)
}

func TestSlowVisitor(t *testing.T) {
	t.Run("who searches", func(t *testing.T) { slowVisitor(t, "/?q=slow") })
	t.Run("who only looks", func(t *testing.T) { slowVisitor(t, "/") })
}

func slowVisitor(t *testing.T, target string) {
	g := town()
	s := &slow{ResponseRecorder: httptest.NewRecorder(), waiting: make(chan struct{}), release: make(chan struct{})}
	var wg sync.WaitGroup
	defer wg.Wait()
	defer close(s.release)
	wg.Go(func() { g.ServeHTTP(s, httptest.NewRequest("GET", target, nil)) })
	select {
	case <-s.waiting:
	case <-time.After(10 * time.Second):
		t.Fatal("no answer to the first visitor after 10 seconds")
	}
	next := make(chan error, 1)
	wg.Go(func() {
		_, _, err := open(g, "post")
		next <- err
	})
	select {
	case err := <-next:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Error("one visitor has a slow connection, and the next search gets no answer for 5 seconds")
	}
}

// On a busy or a small computer the visitors of one day may hardly meet. So there are
// three days, and more threads than processors: the system can stop each one anywhere.
func TestMarketDay(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(32))
	for range 3 {
		marketDay(t)
	}
}

func marketDay(t *testing.T) {
	t.Helper()
	const visitors, each, looks = 40, 25, 100
	type answer struct {
		query string
		last  []string
		err   error
	}
	g := town()
	answers := make(chan answer, visitors*each)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for v := range visitors {
		wg.Go(func() {
			<-start
			for n := range each {
				q := fmt.Sprintf("visitor %d search %d", v, n)
				_, last, err := open(g, q)
				answers <- answer{q, last, err}
			}
		})
	}
	// Some only look at the page, without a word.
	var looked [visitors / 4][looks]answer
	for v := range looked {
		wg.Go(func() {
			<-start
			for n := range looks {
				_, last, err := open(g, "")
				looked[v][n] = answer{"", last, err}
			}
		})
	}
	close(start)
	wg.Wait()
	close(answers)

	// Every search but the first has another one directly before it, and no two
	// searches can have the same one.
	after := map[string]string{}
	pages := []answer{}
	for a := range answers {
		pages = append(pages, a)
		if a.err != nil {
			t.Fatal(a.err)
		}
		if len(a.last) == 0 || len(a.last) > 5 || a.last[0] != a.query {
			t.Fatalf("the page for %q lists %q, want its own search first and at most 5", a.query, a.last)
		}
		before := "(none)"
		if len(a.last) > 1 {
			before = a.last[1]
		}
		if other, taken := after[before]; taken {
			t.Fatalf("the pages for %q and %q both say that %q came directly before.\nSo one of the two searches is missing from the list", other, a.query, before)
		}
		after[before] = a.query
	}

	// Now the order of all searches is known, and every page shows a piece of it.
	place, order := map[string]int{}, []string{}
	for q, ok := after["(none)"]; ok && len(order) < len(pages); q, ok = after[q] {
		place[q] = len(order)
		order = append(order, q)
	}
	for _, some := range looked {
		pages = append(pages, some[:]...)
	}
	for _, a := range pages {
		if a.err != nil {
			t.Fatal(a.err)
		}
		if len(a.last) == 0 {
			continue // somebody looked before the first search
		}
		end := place[a.last[0]] + 1
		piece := slices.Clone(order[max(0, end-5):end])
		if slices.Reverse(piece); !slices.Equal(a.last, piece) {
			t.Fatalf("a page for q=%q lists\n     %q\nwant %q\nThese are the searches before %q, as the other pages show them", a.query, a.last, piece, a.last[0])
		}
	}
}
