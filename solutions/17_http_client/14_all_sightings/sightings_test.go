package sightings

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const testRegion = "Cape & Bay 100%"

// fakeBirds is the server on this computer. It knows the answer to each cursor, and notes
// what it was asked for. The first page has the cursor "".
type fakeBirds struct {
	*httptest.Server
	pages map[string]string // what the body of a page is, or a status such as "503"
	asked []string
	open  int // bodies that the client has not closed yet
	sent  int // requests that went through the client
}

func newFakeBirds(t *testing.T, pages map[string]string) *fakeBirds {
	b := &fakeBirds{pages: pages}
	b.Server = httptest.NewServer(http.HandlerFunc(b.answer))
	t.Cleanup(b.Close)
	return b
}

func (b *fakeBirds) answer(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	cursor := query.Get("cursor")
	b.asked = append(b.asked, cursor)
	page, ok := b.pages[cursor]
	var status int
	switch {
	case len(b.asked) > 20: // nobody needs so many pages, so a loop without an end stops here
		http.Error(w, "too many requests", http.StatusTooManyRequests)
	case r.Method != "GET" || r.URL.Path != "/sightings" || query.Get("region") != testRegion:
		http.Error(w, "want GET /sightings with the region", http.StatusBadRequest)
	case !ok:
		http.Error(w, "unknown cursor", http.StatusBadRequest)
	case len(page) == 3:
		fmt.Sscan(page, &status)
		w.WriteHeader(status)
		io.WriteString(w, pageText("null", 9))
	default:
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, page)
	}
}

// RoundTrip lets the tests see which bodies are open.
func (b *fakeBirds) RoundTrip(r *http.Request) (*http.Response, error) {
	b.sent++
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err == nil {
		b.open++
		resp.Body = &watchedBody{ReadCloser: resp.Body, server: b}
	}
	return resp, err
}

type watchedBody struct {
	io.ReadCloser
	server *fakeBirds
	closed bool
}

func (b *watchedBody) Close() error {
	if !b.closed {
		b.closed = true
		b.server.open--
	}
	return b.ReadCloser.Close()
}

// pageText is the body of a page with these ids. next is a cursor, or null.
func pageText(next string, ids ...int) string {
	list := []string{}
	for _, id := range ids {
		list = append(list, fmt.Sprintf(`{"id": %d, "species": "Crane", "count": 2}`, id))
	}
	if next != "null" {
		next = fmt.Sprintf("%q", next)
	}
	return fmt.Sprintf(`{"sightings": [%s], "next": %s}`, strings.Join(list, ", "), next)
}

// read loops to the end, also after an error, and returns what came.
func (b *fakeBirds) read(t *testing.T) (ids []int, errs []error) {
	t.Helper()
	for s, err := range Sightings(t.Context(), &http.Client{Transport: b}, b.URL, testRegion) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ids = append(ids, s.ID)
	}
	return ids, errs
}

func (b *fakeBirds) wantAll(t *testing.T, want, asked []string, wantIDs ...int) {
	t.Helper()
	ids, errs := b.read(t)
	if !slices.Equal(ids, wantIDs) || len(errs) > 0 {
		t.Errorf("the pages are\n%s\nand the loop got the ids %v and the errors %v, want %v and none", strings.Join(want, "\n"), ids, errs, wantIDs)
	}
	if !slices.Equal(b.asked, asked) {
		t.Errorf("the server was asked for the cursors %q, want %q", b.asked, asked)
	}
	if b.sent != len(b.asked) {
		t.Errorf("the server got %d requests, and %d of them went through client, want all", len(b.asked), b.sent)
	}
}

func TestOnePage(t *testing.T) {
	b := newFakeBirds(t, map[string]string{
		"": `{"sightings": [{"id": 5120, "species": "Little Egret", "count": 3}, {"id": 5122, "species": "Common Crane", "count": 41}], "next": null}`,
	})
	var got []Sighting
	for s, err := range Sightings(t.Context(), b.Client(), b.URL, testRegion) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, s)
	}
	if want := []Sighting{{5120, "Little Egret", 3}, {5122, "Common Crane", 41}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAllPages(t *testing.T) {
	odd := `MjAy+Ni0x/MQ==&region=é %2B#7`
	for _, cursors := range [][]string{{"b", "c"}, {odd, "c"}} {
		first, second, third := pageText(cursors[0], 1, 2), pageText(cursors[1], 3), pageText("null", 4, 5)
		b := newFakeBirds(t, map[string]string{"": first, cursors[0]: second, cursors[1]: third})
		b.wantAll(t, []string{first, second, third}, append([]string{""}, cursors...), 1, 2, 3, 4, 5)
	}
}

func TestEmptyPages(t *testing.T) {
	first, second, third, last := pageText("b"), pageText("c", 1), pageText("d"), pageText("null", 9)
	b := newFakeBirds(t, map[string]string{"": first, "b": second, "c": third, "d": last})
	b.wantAll(t, []string{first, second, third, last}, []string{"", "b", "c", "d"}, 1, 9)

	b = newFakeBirds(t, map[string]string{"": pageText("null")})
	b.wantAll(t, []string{pageText("null")}, []string{""})
}

func TestLoopStopsEarly(t *testing.T) {
	for _, tt := range []struct {
		most  int
		asked []string
	}{
		{1, []string{""}},
		{2, []string{""}}, // the last one of a page: the next page is not needed yet
		{3, []string{"", "b"}},
	} {
		b := newFakeBirds(t, map[string]string{"": pageText("b", 1, 2), "b": pageText("c", 3, 4), "c": pageText("null", 5)})
		n := 0
		for _, err := range Sightings(t.Context(), &http.Client{Transport: b}, b.URL, testRegion) {
			if err != nil {
				t.Fatal(err)
			}
			if n++; n == tt.most {
				break
			}
		}
		if !slices.Equal(b.asked, tt.asked) {
			t.Errorf("a loop that stops after %d sightings: the server was asked for the cursors %q, want %q", tt.most, b.asked, tt.asked)
		}
	}
}

func TestPageFails(t *testing.T) {
	for _, tt := range []struct {
		what, body, inText string
	}{
		{"has the status 503", "503", "503"},
		{"has the status 404", "404", "404"},
		{"has the status 206", "206", "206"},
		{"is cut off", `{"sightings": [{"id": 3, "species": "Crane", "count": 2}, {"id": 4,`, ""},
		{"is no JSON", "<html>Back at 6</html>", ""},
		{"has no list", `{"message": "Back at 6"}`, ""},
		{"has null instead of a list", `{"sightings": null, "next": null}`, ""},
	} {
		b := newFakeBirds(t, map[string]string{"": pageText("b", 1, 2), "b": tt.body, "c": pageText("null", 5)})
		ids, errs := b.read(t)
		if len(errs) != 1 {
			t.Errorf("the second page %s, and the loop got the errors %q, want exactly one", tt.what, errs)
			continue
		}
		if !slices.Equal(ids, []int{1, 2}) {
			t.Errorf("the second page %s, and the loop got the ids %v, want [1 2] from the first page", tt.what, ids)
		}
		if !strings.Contains(errs[0].Error(), tt.inText) {
			t.Errorf("the second page %s, and the error is %q, want the status in it", tt.what, errs[0])
		}
		if b.open != 0 {
			t.Errorf("the second page %s, and after the loop %d bodies are still open", tt.what, b.open)
		}
	}
}

func TestNoServer(t *testing.T) {
	b := newFakeBirds(t, nil)
	b.Close()
	if ids, errs := b.read(t); len(ids) != 0 || len(errs) != 1 {
		t.Errorf("nobody answers, and the loop got the ids %v and the errors %q, want exactly one error", ids, errs)
	}
}

func TestCircle(t *testing.T) {
	for _, tt := range []struct {
		what  string
		pages map[string]string
	}{
		{"page 2 leads to itself", map[string]string{"": pageText("b", 1), "b": pageText("b", 2)}},
		{"page 3 leads back to page 2", map[string]string{"": pageText("b", 1), "b": pageText("c", 2), "c": pageText("b", 3)}},
		{"page 4 leads back to page 2", map[string]string{"": pageText("b", 1), "b": pageText("c", 2), "c": pageText("d", 3), "d": pageText("b", 4)}},
	} {
		b := newFakeBirds(t, tt.pages)
		ids, errs := b.read(t)
		if len(b.asked) > len(tt.pages) {
			t.Errorf("%s, and the server was asked for the cursors %q, want each one once", tt.what, b.asked)
		}
		if len(errs) != 1 || len(ids) < 1 || ids[0] != 1 {
			t.Errorf("%s, and the loop got the ids %v and the errors %q, want the first page and exactly one error", tt.what, ids, errs)
		}
	}
}

func TestCancelledOnTheWay(t *testing.T) {
	for _, tt := range []struct {
		what, cursor string
		ids          []int
	}{
		{"first", "", nil},
		{"second", "b", []int{1}},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") != tt.cursor {
				io.WriteString(w, pageText("b", 1))
				return
			}
			cancel() // the page is on its way now, and it never arrives
			select {
			case <-r.Context().Done():
			case <-time.After(10 * time.Second): // only for a client that waits all the same
			}
		}))
		defer server.Close()
		var ids []int
		var errs []error
		for s, err := range Sightings(ctx, server.Client(), server.URL, testRegion) {
			if err != nil {
				errs = append(errs, err)
				continue
			}
			ids = append(ids, s.ID)
		}
		if !slices.Equal(ids, tt.ids) || len(errs) != 1 || !errors.Is(errs[0], context.Canceled) {
			t.Errorf("ctx was cancelled during the %s page. Got the ids %v and the errors %q, want %v and one error that wraps %q", tt.what, ids, errs, tt.ids, context.Canceled)
		}
	}
}

func TestBodiesAreClosed(t *testing.T) {
	b := newFakeBirds(t, map[string]string{"": pageText("b", 1, 2), "b": pageText("c", 3), "c": pageText("null", 4)})
	for s, err := range Sightings(t.Context(), &http.Client{Transport: b}, b.URL, testRegion) {
		if err != nil {
			t.Fatal(err)
		}
		if b.open != 0 {
			t.Fatalf("the loop has sighting %d, and %d bodies are still open, want 0", s.ID, b.open)
		}
	}
}

func TestSecondLoop(t *testing.T) {
	b := newFakeBirds(t, map[string]string{"": pageText("b", 1, 2), "b": pageText("c", 3), "c": pageText("null", 4)})
	all := Sightings(t.Context(), &http.Client{Transport: b}, b.URL, testRegion)
	for s := range all {
		if s.ID == 3 {
			break // on the second page
		}
	}
	for round := range 2 {
		var ids []int
		for s, err := range all {
			if err != nil {
				t.Fatalf("loop %d over the same iterator: %v", round+2, err)
			}
			ids = append(ids, s.ID)
		}
		if want := []int{1, 2, 3, 4}; !slices.Equal(ids, want) {
			t.Errorf("loop %d over the same iterator got %v, want %v", round+2, ids, want)
		}
	}
}
