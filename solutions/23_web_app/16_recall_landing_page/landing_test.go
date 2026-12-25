package landing

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func get(target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	Handler(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestConcurrentRequests(t *testing.T) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	bodies := make([]string, 50)
	for i := range bodies {
		wg.Go(func() {
			<-start
			bodies[i] = get("/?name=ada").Body.String()
		})
	}
	close(start)
	wg.Wait()
	for i, b := range bodies {
		if want := "<h1>Hello, ada</h1>"; b != want {
			t.Fatalf("request %d: body = %q, want %q", i, b, want)
		}
	}
	if Parses != 1 {
		t.Errorf("the template was parsed %d times, want 1", Parses)
	}
}

func TestEscapesTheName(t *testing.T) {
	got := get("/?name=%3Cb%3Ex%3C/b%3E").Body.String()
	if want := "<h1>Hello, &lt;b&gt;x&lt;/b&gt;</h1>"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if Parses != 1 {
		t.Errorf("the template was parsed %d times by now, want 1", Parses)
	}
}
