package livebids

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// patience is how long a test waits for something that should happen at once.
const patience = 2 * time.Second

// visit is one connection of a browser.
type visit struct {
	events chan event
	leave  func()
	left   chan struct{} // closed when the handler has returned
}

type event struct{ id, data string }

// open connects a browser to the auction. lastID is its Last-Event-ID, if it has one.
func open(t *testing.T, a *Auction, lastID string) *visit {
	t.Helper()
	v := &visit{events: make(chan event, 100), left: make(chan struct{})}
	live := Live(a)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(v.left)
		live.ServeHTTP(w, r)
	}))
	// srv.Close would wait for a handler that never returns.
	t.Cleanup(func() { srv.Listener.Close(); srv.CloseClientConnections() })

	ctx, cancel := context.WithCancel(t.Context())
	v.leave = cancel
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if lastID != "" {
		req.Header.Set("Last-Event-ID", lastID)
	}
	timer := time.AfterFunc(patience, cancel)
	resp, err := http.DefaultClient.Do(req)
	if !timer.Stop() || err != nil {
		t.Fatalf("the browser has waited %v for the answer to start. Error: %v", patience, err)
	}
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Errorf("the Content-Type is %q, want text/event-stream", got)
	}
	go func() {
		defer resp.Body.Close()
		defer close(v.events)
		read(bufio.NewScanner(resp.Body), v.events)
	}()
	return v
}

// read splits an answer into events, as a browser does.
func read(lines *bufio.Scanner, events chan<- event) {
	var e event
	for lines.Scan() {
		name, value, _ := strings.Cut(lines.Text(), ":")
		value = strings.TrimPrefix(value, " ")
		switch {
		case lines.Text() == "":
			if e.data != "" {
				events <- e
			}
			e.data = ""
		case name == "id":
			e.id = value
		case name == "data":
			e.data += value
		}
	}
}

// want reads the next events and compares them with these bids.
func (v *visit) want(t *testing.T, bids ...Bid) {
	t.Helper()
	for _, bid := range bids {
		select {
		case e, ok := <-v.events:
			if !ok {
				t.Fatalf("the answer ended, and bid %d has not come", bid.ID)
			}
			var got Bid
			if err := json.Unmarshal([]byte(e.data), &got); err != nil {
				t.Fatalf("the data of an event is %q, want JSON: %v", e.data, err)
			}
			if got != bid || e.id != strconv.Itoa(bid.ID) {
				t.Errorf("got the event with id %q and data %s, want the id \"%d\" and %+v", e.id, e.data, bid.ID, bid)
			}
		case <-time.After(patience):
			t.Fatalf("bid %d has not come as an event after %v", bid.ID, patience)
		}
	}
}

// wantNoMore checks that no other event has come.
func (v *visit) wantNoMore(t *testing.T) {
	t.Helper()
	select {
	case e, ok := <-v.events:
		if ok {
			t.Errorf("got one event too many: id %q, data %s", e.id, e.data)
		}
	case <-time.After(50 * time.Millisecond): // a real wait: only time shows that nothing comes
	}
}

func TestBidsComeAtOnce(t *testing.T) {
	a := NewAuction()
	v := open(t, a, "")
	a.Place("Ada", 100)
	v.want(t, Bid{1, "Ada", 100})
	a.Place("Bo\nid: 9", 120) // a name with a line break in it
	v.want(t, Bid{2, "Bo\nid: 9", 120})
	a.Place("Ada", 125)
	a.Place("Cy", 130)
	v.want(t, Bid{3, "Ada", 125}, Bid{4, "Cy", 130})
	v.wantNoMore(t)
}

func TestBrowserComesBack(t *testing.T) {
	a := NewAuction()
	a.Place("Ada", 100)
	a.Place("Bo", 120)
	v := open(t, a, "")
	v.want(t, Bid{1, "Ada", 100}, Bid{2, "Bo", 120})
	v.leave()

	a.Place("Cy", 130)
	a.Place("Ada", 140)
	v = open(t, a, "2")
	v.want(t, Bid{3, "Cy", 130}, Bid{4, "Ada", 140})
	v.wantNoMore(t)
	v.leave()

	v = open(t, a, "4")
	v.wantNoMore(t)
	a.Place("Bo", 150)
	v.want(t, Bid{5, "Bo", 150})

	for _, id := range []string{"yesterday", "1.5", "2 goals", "-1"} {
		v = open(t, a, id)
		select {
		case e := <-v.events:
			if e.id != "1" {
				t.Errorf("with the Last-Event-ID %q the first event has the id %s, want 1", id, e.id)
			}
		case <-time.After(patience):
			t.Errorf("with the Last-Event-ID %q no event has come after %v", id, patience)
		}
		v.leave()
	}
}

// page is a browser without a network. It counts how often the handler sends.
type page struct {
	*httptest.ResponseRecorder
	flushes int
	leave   func()
	gone    bool // ends a handler that still sends
}

func (p *page) Write(b []byte) (int, error) {
	if p.gone {
		runtime.Goexit()
	}
	return p.ResponseRecorder.Write(b)
}

func (p *page) Flush() {
	if p.gone {
		runtime.Goexit()
	}
	if p.flushes++; p.flushes == 1000 {
		p.leave() // stops a handler that never rests
	}
	p.ResponseRecorder.Flush()
}

func TestQuietAuction(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := NewAuction()
		ctx, leave := context.WithCancel(t.Context())
		defer leave()
		p := &page{ResponseRecorder: httptest.NewRecorder(), leave: leave}
		returned := false
		go func() {
			Live(a).ServeHTTP(p, httptest.NewRequestWithContext(ctx, "GET", "/live", nil))
			returned = true
		}()
		time.Sleep(time.Minute + 300*time.Millisecond) // of the test's own clock
		synctest.Wait()
		if p.flushes >= 1000 {
			t.Fatal("nobody bid for a minute, and the handler has sent 1000 times. It has to wait for more")
		}
		a.Place("Ada", 100)
		synctest.Wait()
		if !strings.Contains(p.Body.String(), "Ada") {
			t.Error("Place was called, and the bid has not left the server. Does the handler look only now and then?")
		}
		leave()
		synctest.Wait()
		if !returned {
			t.Error("the browser has left, nobody bids, and the handler is still running")
			p.gone = true
			a.Place("Bo", 120) // wakes the handler, so that it can end
			synctest.Wait()
		} else if leftBehind("08_live_bids.Live") {
			t.Error("the handler has returned, and a goroutine that it started is still running")
		}
	})
}

func TestBrowserLeaves(t *testing.T) {
	a := NewAuction()
	v := open(t, a, "")
	a.Place("Ada", 100)
	v.want(t, Bid{1, "Ada", 100})
	v.leave()
	select {
	case <-v.left:
	case <-time.After(patience):
		t.Errorf("the browser left %v ago, nobody bids, and the handler is still running", patience)
	}
}

// leftBehind reports whether a goroutine of this synctest.Test still runs the function name.
func leftBehind(name string) bool {
	stacks := make([]byte, 1<<20)
	stacks = stacks[:runtime.Stack(stacks, true)]
	for one := range strings.SplitSeq(string(stacks), "\n\n") {
		if first, _, _ := strings.Cut(one, "\n"); strings.Contains(first, "synctest bubble") && strings.Contains(one, name) {
			return true
		}
	}
	return false
}
