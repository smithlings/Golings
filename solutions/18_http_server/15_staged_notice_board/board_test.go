package noticeboard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// phone is the app of somebody in the village.
type phone struct {
	t      *testing.T
	server *httptest.Server
}

func newPhone(t *testing.T) phone {
	server := httptest.NewServer(NewBoard().Routes())
	t.Cleanup(server.Close)
	return phone{t, server}
}

// put puts a notice up and returns it with its id.
func (p phone) put(topic, text string) Notice {
	p.t.Helper()
	body, _ := json.Marshal(map[string]string{"topic": topic, "text": text})
	resp, err := http.Post(p.server.URL+"/notices", "application/json", strings.NewReader(string(body)))
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close()
	var n Notice
	if err := json.NewDecoder(resp.Body).Decode(&n); err != nil || resp.StatusCode != http.StatusCreated {
		p.t.Fatalf("POST /notices: %s, %v", resp.Status, err)
	}
	return n
}

// get returns the notices at path, which may be the next of an earlier answer, and the
// next of this one.
func (p phone) get(path string) (notices []Notice, next string) {
	p.t.Helper()
	base, _ := url.Parse(p.server.URL)
	to, err := base.Parse(path)
	if err != nil {
		p.t.Fatalf("%q is not an address: %v", path, err)
	}
	resp, err := http.Get(to.String())
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		p.t.Fatal(err)
	}
	body = bytes.TrimSpace(body)
	if resp.StatusCode != http.StatusOK {
		p.t.Fatalf("GET %s: %s %q, want 200 OK", path, resp.Status, body)
	}
	var answer struct {
		Notices []Notice
		Next    string
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		p.t.Fatalf("GET %s: %v in %s", path, err, body)
	}
	if answer.Notices == nil {
		p.t.Fatalf("GET %s: %s, want a list called notices, and [] if it is empty", path, body)
	}
	return answer.Notices, answer.Next
}

func ids(notices []Notice) []int64 {
	var ids []int64
	for _, n := range notices {
		ids = append(ids, n.ID)
	}
	return ids
}

func TestList(t *testing.T) {
	p := newPhone(t)
	if got, _ := p.get("/notices"); len(got) != 0 {
		t.Errorf("a new board shows %v, want nothing", got)
	}
	cat := p.put("lost", "A grey cat, answers to Bert")
	bike := p.put("for sale", "A bike, hardly used")
	choir := p.put("music", "The choir looks for a tenor")
	if got, _ := p.get("/notices"); !slices.Equal(got, []Notice{choir, bike, cat}) {
		t.Errorf("the board shows\n%v, want the newest first:\n%v", got, []Notice{choir, bike, cat})
	}
	if again, _ := p.get("/notices"); !slices.Equal(again, []Notice{choir, bike, cat}) {
		t.Errorf("the second time the board shows\n%v, want the same as before", again)
	}
}

func TestManyPeople(t *testing.T) {
	p := newPhone(t)
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() { p.put("lost", fmt.Sprint("umbrella ", i)) })
		wg.Go(func() {
			if got, _ := p.get("/notices"); !newestFirst(got) {
				t.Errorf("while others put notices up, the board shows the ids %v, want the newest first", ids(got))
			}
		})
	}
	wg.Wait()
	if got, _ := p.get("/notices"); len(got) != 10 || !newestFirst(got) {
		t.Errorf("10 people put a notice up, and the board shows the ids %v", ids(got))
	}
}

// Here the requests go to the handler without a network, so that they really meet.
func TestManyPeopleWithoutANetwork(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4)) // also on a computer with one processor
	board := NewBoard().Routes()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			body := fmt.Sprintf(`{"topic": "lost", "text": "umbrella %d"}`, i)
			<-start
			board.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/notices", strings.NewReader(body)))
		})
		wg.Go(func() {
			answer := httptest.NewRecorder()
			<-start
			board.ServeHTTP(answer, httptest.NewRequest("GET", "/notices", nil))
			var got struct{ Notices []Notice }
			if err := json.Unmarshal(answer.Body.Bytes(), &got); err != nil || !newestFirst(got.Notices) {
				t.Errorf("while others put notices up, the board shows the ids %v (%v), want the newest first", ids(got.Notices), err)
			}
		})
	}
	close(start)
	wg.Wait()
}

func newestFirst(notices []Notice) bool {
	return slices.IsSortedFunc(notices, func(a, b Notice) int { return int(b.ID - a.ID) })
}
