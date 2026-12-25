//go:build stage3

// Stage 3 of 3. Two wishes from the village. People want to see one topic only:
// GET /notices?topic=lost returns the notices on that topic, 20 at a time and with
// next, by the same rules. A topic can be any text, such as "bus & train". And whoever has
// found the cat takes the notice down: DELETE /notices/{id} answers 204, and 404 if there
// is no such notice. That can happen to any notice while somebody is reading. Whoever
// follows next still sees each notice that hangs there all the time, once. If all the older
// ones were taken down meanwhile, the last answer is an empty list.

package noticeboard

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

func (p phone) takeDown(id any) (status int) {
	p.t.Helper()
	req, _ := http.NewRequest("DELETE", fmt.Sprint(p.server.URL, "/notices/", id), nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestTakeDown(t *testing.T) {
	p := newPhone(t)
	cat, bike, choir := p.put("lost", "cat"), p.put("for sale", "bike"), p.put("music", "choir")
	if got := p.takeDown(bike.ID); got != http.StatusNoContent {
		t.Fatalf("DELETE of a notice: status %d, want 204", got)
	}
	if got, _ := p.get("/notices"); !slices.Equal(got, []Notice{choir, cat}) {
		t.Errorf("the bike was sold, and the board shows %v, want %v", got, []Notice{choir, cat})
	}
	for _, id := range []int64{bike.ID, 99} {
		if got := p.takeDown(id); got != http.StatusNotFound {
			t.Errorf("DELETE of notice %d, which does not hang there: status %d, want 404", id, got)
		}
	}
	p.takeDown(choir.ID)
	if n := p.put("music", "tenor found"); n.ID <= choir.ID {
		t.Errorf("the newest notice %d was taken down, and the one after it got the id %d, want a higher one", choir.ID, n.ID)
	}
}

func TestOneTopic(t *testing.T) {
	for _, topic := range []string{"lost", "bus & train", "50% off", "a+b=c", "Fundbüro"} {
		p := newPhone(t)
		var want []Notice
		for i := range 45 {
			want = append(want, p.put(topic, fmt.Sprint(i)))
			p.put("other", "x")
			p.put("other", "y")
		}
		slices.Reverse(want)
		got := p.readAll("/notices?topic="+url.QueryEscape(topic), func(int) { p.put(topic, "new"); p.put("other", "z") })
		if !slices.Equal(got, want) {
			t.Fatalf("45 notices on %q, and following next gave %d with the ids\n%v, want\n%v", topic, len(got), ids(got), ids(want))
		}
	}
	p := newPhone(t)
	p.put("lost", "cat")
	for range 25 {
		p.put("other", "x")
	}
	if got := p.readAll("/notices?topic=lost", nil); len(got) != 1 {
		t.Errorf("one notice of 26 is on lost, and the board shows %v", got)
	}
	if got := p.readAll("/notices?topic=other", nil); len(got) != 25 {
		t.Errorf("25 notices of 26 are on other, and the board shows %d", len(got))
	}
	if got := p.readAll("/notices?topic=nobody", nil); len(got) != 0 {
		t.Errorf("no notice is on nobody, and the board shows %v", got)
	}
}

func TestTakenDownMeanwhile(t *testing.T) {
	// The numbers count from the newest notice, which is 0. An answer has 20.
	for _, tt := range []struct {
		what string
		down []int
	}{
		{"the last notice of the first answer", []int{19}},
		{"the first notice of the second answer", []int{20}},
		{"the two notices between the first and the second answer", []int{19, 20}},
		{"the oldest notice", []int{64}},
		{"all notices of the first answer", upTo(0, 20)},
		{"the last notice of the first answer and all of the second", upTo(19, 40)},
		{"all older notices", upTo(20, 65)},
	} {
		for _, path := range []string{"/notices", "/notices?topic=lost"} {
			p := newPhone(t)
			before := p.fill(65)
			got := p.readAll(path, func(page int) {
				if page > 1 {
					return
				}
				for _, i := range tt.down {
					if got := p.takeDown(before[i].ID); got != http.StatusNoContent {
						t.Fatalf("DELETE of notice %d: status %d, want 204", before[i].ID, got)
					}
				}
			})
			want := slices.Clone(before[:20]) // seen before anything was taken down
			for i, n := range before[20:] {
				if !slices.Contains(tt.down, i+20) {
					want = append(want, n)
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("GET %s, and after the first answer %s went away. Following next gave the ids\n%v, want\n%v", path, tt.what, ids(got), ids(want))
			}
		}
	}
}

func TestEverybodyAtOnce(t *testing.T) {
	p := newPhone(t)
	stay := p.fill(30)
	go30 := p.fill(30)
	var wg sync.WaitGroup
	wg.Go(func() {
		for _, n := range go30 {
			p.takeDown(n.ID)
		}
	})
	wg.Go(func() { p.fill(30) })
	for range 3 {
		wg.Go(func() {
			got := p.readAll("/notices", nil)
			for _, n := range stay {
				if !slices.Contains(got, n) {
					t.Errorf("notice %d was there all the time, and a reader did not see it", n.ID)
				}
			}
			if !newestFirst(got) {
				t.Errorf("a reader saw the ids %v, want the newest first", ids(got))
			}
		})
	}
	wg.Wait()
}

// Many people take down different notices at the same time, and nobody else's goes with
// them. The requests go to the handler without a network, so that they really meet.
func TestManyTakeDown(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4)) // also on a computer with one processor
	for range 15 {                                  // two of them have to meet at the wrong moment
		if manyTakeDown(t); t.Failed() {
			return
		}
	}
}

func manyTakeDown(t *testing.T) {
	const n = 200
	board := NewBoard().Routes()
	for i := range n {
		body := fmt.Sprintf(`{"topic": "lost", "text": "umbrella %d"}`, i)
		board.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/notices", strings.NewReader(body)))
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var bad sync.Once
	for id := 1; id <= n; id += 2 {
		wg.Go(func() {
			answer := httptest.NewRecorder()
			<-start
			board.ServeHTTP(answer, httptest.NewRequest("DELETE", fmt.Sprint("/notices/", id), nil))
			if answer.Code != http.StatusNoContent {
				bad.Do(func() { t.Errorf("DELETE of notice %d: status %d, want 204", id, answer.Code) })
			}
		})
		wg.Go(func() { // and others read the board meanwhile
			<-start
			board.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/notices", nil))
		})
	}
	close(start)
	wg.Wait()
	if t.Failed() {
		return
	}
	server := httptest.NewServer(board)
	defer server.Close()
	var want []int64
	for id := int64(n); id > 0; id -= 2 {
		want = append(want, id)
	}
	if left := ids(phone{t, server}.readAll("/notices", nil)); !slices.Equal(left, want) {
		t.Errorf("of 200 notices, 100 people took down one each with an odd id, all at the same time. The board shows the ids\n%v, want\n%v", left, want)
	}
}

func upTo(from, to int) (all []int) {
	for i := from; i < to; i++ {
		all = append(all, i)
	}
	return all
}
