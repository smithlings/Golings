package links

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCreateAndRedirect(t *testing.T) {
	api := NewServer().Routes()

	rec := do(api, "POST", "/links", `{"url":"https://go.dev/doc/modules/layout"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /links: status %d, want 201 (%s)", rec.Code, rec.Body)
	}
	if ct := rec.Result().Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("POST /links: Content-Type %q, want application/json", ct)
	}
	var link Link
	if err := json.NewDecoder(rec.Body).Decode(&link); err != nil {
		t.Fatalf("POST /links: body is not a Link: %v", err)
	}
	if link.Code != "rs" || link.URL != "https://go.dev/doc/modules/layout" {
		t.Errorf("POST /links = %+v, want code rs (1000 in base 36)", link)
	}
	if loc := rec.Header().Get("Location"); loc != "/rs" {
		t.Errorf("Location = %q, want /rs", loc)
	}

	rec = do(api, "GET", "/rs", "")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://go.dev/doc/modules/layout" {
		t.Errorf("GET /rs: %d to %q, want 302 to the stored URL", rec.Code, rec.Header().Get("Location"))
	}
	if rec := do(api, "GET", "/nope", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /nope: status %d, want 404", rec.Code)
	}
}

func TestRejectsBadInput(t *testing.T) {
	api := NewServer().Routes()
	for _, body := range []string{`not json`, `{"url":"go.dev"}`, `{"url":"ftp://go.dev"}`, `{"url":""}`} {
		rec := do(api, "POST", "/links", body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("POST /links %s: status %d, want 400", body, rec.Code)
			continue
		}
		var e struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&e); err != nil || e.Error == "" {
			t.Errorf("POST /links %s: want a JSON {\"error\": ...} body", body)
		}
	}
}

func TestConcurrentCreates(t *testing.T) {
	api := NewServer().Routes()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { do(api, "POST", "/links", `{"url":"https://pkg.go.dev"}`) })
	}
	wg.Wait()
	var links []Link
	json.NewDecoder(do(api, "GET", "/links", "").Body).Decode(&links)
	if len(links) != 20 {
		t.Errorf("GET /links listed %d links after 20 creates, want 20 distinct codes", len(links))
	}
}
