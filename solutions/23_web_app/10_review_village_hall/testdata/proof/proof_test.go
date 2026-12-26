package proof

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	hall "github.com/smithlings/golings/solutions/23_web_app/10_review_village_hall/testdata/after"
)

var day = time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)

func post(site http.Handler, path string, pairs ...string) *httptest.ResponseRecorder {
	form := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		form.Set(pairs[i], pairs[i+1])
	}
	r := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	site.ServeHTTP(w, r)
	return w
}

func show(site http.Handler) string {
	w := httptest.NewRecorder()
	site.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	return w.Body.String()
}

func TestABookingIsLost(t *testing.T) {
	// The clock is read between the check and the change. Tom's request
	// arrives at that moment.
	var meanwhile func()
	site := hall.NewApp(func() time.Time {
		if do := meanwhile; do != nil {
			meanwhile = nil
			do()
		}
		return day
	}).Routes()
	post(site, "/book", "day", "2026-05-04", "name", "Ana")
	meanwhile = func() {
		if w := post(site, "/book", "day", "2026-05-09", "name", "Tom"); w.Code != 303 {
			t.Errorf("Tom: status %d, want 303", w.Code)
		}
	}
	if w := post(site, "/move", "from", "2026-05-04", "to", "2026-05-09"); w.Code != 303 {
		t.Errorf("Ana: status %d, want 303", w.Code)
	}
	if got := show(site); strings.Contains(got, "Tom") || !strings.Contains(got, "2026-05-09: Ana") {
		t.Errorf("want Tom's booking gone:\n%s", got)
	}
}

func newSite() http.Handler {
	site := hall.NewApp(func() time.Time { return day }).Routes()
	post(site, "/book", "day", "2026-05-04", "name", "Ana")
	return site
}

func TestAReloadSendsTheMessageAgain(t *testing.T) {
	site := newSite()
	for range 2 {
		if w := post(site, "/message", "day", "2026-05-04", "text", "40 more chairs"); w.Code != 200 {
			t.Errorf("status %d, want the page itself with 200", w.Code)
		}
	}
	if n := strings.Count(show(site), "40 more chairs"); n != 2 {
		t.Errorf("the message is there %d times, want 2", n)
	}
}

func TestTheCutGoesThroughALetter(t *testing.T) {
	site := newSite()
	text := strings.Repeat("a", 199) + "é"
	if n := utf8.RuneCountInString(text); n != 200 {
		t.Fatalf("%d characters, want the allowed 200", n)
	}
	post(site, "/message", "day", "2026-05-04", "text", text)
	if got := show(site); utf8.ValidString(got) && !strings.Contains(got, "\uFFFD") || strings.Contains(got, "é") {
		t.Errorf("want half an é:\n%q", got)
	}
}

func TestAMessageCannotBringItsOwnHTML(t *testing.T) {
	site := newSite()
	post(site, "/message", "day", "2026-05-04", "text", "<script>alert(1)</script>\n\"><img src=x onerror='alert(1)'>&lt;b&gt;")
	got := show(site)
	for _, bad := range []string{"<script", "<img", "&lt;b&gt;"} {
		if strings.Contains(got, bad) {
			t.Errorf("found %s in\n%s", bad, got)
		}
	}
	if !strings.Contains(got, "<br>") {
		t.Errorf("the line break is gone:\n%s", got)
	}
}

func TestSmallThingsThatAreRight(t *testing.T) {
	site := newSite()
	if w := post(site, "/move", "from", "2026-05-04", "to", "2026-05-04"); w.Code != 409 {
		t.Errorf("to the same day: status %d", w.Code)
	}
	if w := post(site, "/move", "from", "2026-05-20", "to", "2026-05-21"); w.Code != 404 {
		t.Errorf("no booking: status %d", w.Code)
	}
	if w := post(site, "/move", "from", "2026-05-04", "to", "soon"); w.Code != 422 {
		t.Errorf("not a day: status %d", w.Code)
	}
	if got := show(site); !strings.Contains(got, "2026-05-04: Ana") {
		t.Errorf("page:\n%s", got)
	}
}

func TestAnErrorIsPlainText(t *testing.T) {
	w := post(newSite(), "/move", "from", "<script>alert(1)</script>", "to", "2026-05-20")
	if w.Code != 404 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("status %d, headers %v, want plain text", w.Code, w.Header())
	}
}

func TestASecondMessageKeepsTheFirst(t *testing.T) {
	site := newSite()
	post(site, "/message", "day", "2026-05-04", "text", "one")
	post(site, "/message", "day", "2026-05-04", "text", "two")
	if got := show(site); !strings.Contains(got, "<p>one</p>\n<p>two</p>") {
		t.Errorf("page:\n%s", got)
	}
}

// Run with -race as well: pages are built while messages are added.
func TestAPageDuringNewMessages(t *testing.T) {
	site := newSite()
	post(site, "/message", "day", "2026-05-04", "text", "first")
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				post(site, "/message", "day", "2026-05-04", "text", "more")
			}
		})
		wg.Go(func() {
			for range 50 {
				if got := show(site); !strings.Contains(got, "<p>first</p>") || strings.Contains(got, "<p></p>") {
					t.Errorf("page:\n%s", got)
				}
			}
		})
	}
	wg.Wait()
	if n := strings.Count(show(site), "<p>more</p>"); n != 200 {
		t.Errorf("%d messages, want 200", n)
	}
}

func TestACloneNeverSeesTheNewMessage(t *testing.T) {
	// Room for one more message, so append writes into the shared array.
	days := map[string]hall.Booking{"2026-05-04": {Messages: append(make([]string, 0, 2), "one")}}
	page := maps.Clone(days)
	b := days["2026-05-04"]
	b.Messages = append(b.Messages, "two")
	days["2026-05-04"] = b
	old := page["2026-05-04"].Messages
	if &old[0] != &b.Messages[0] {
		t.Error("the two do not share an array")
	}
	if len(old) != 1 || old[0] != "one" {
		t.Errorf("the page has %v", old)
	}
}
