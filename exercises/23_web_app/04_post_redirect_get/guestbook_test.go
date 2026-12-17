package postredirectget

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPostRedirectGet(t *testing.T) {
	g := &Guestbook{}
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	// The client follows redirects the way a browser does.
	resp, err := srv.Client().PostForm(srv.URL+"/entries", url.Values{"text": {"Lovely talk"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Request.Method != http.MethodGet || resp.Request.URL.Path != "/" {
		t.Errorf("after the POST the browser is at %s %s, want GET /: a reload would post the entry again. Answer a saved entry with a redirect instead of the page",
			resp.Request.Method, resp.Request.URL.Path)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/entries", strings.NewReader("text=Second"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	g.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Errorf("POST /entries: %d Location %q, want 303 See Other to / (http.Redirect): 303 makes the browser follow with GET", rec.Code, rec.Header().Get("Location"))
	}
}

func TestInvalidIsNotRedirected(t *testing.T) {
	g := &Guestbook{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/entries", strings.NewReader("text=+"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	g.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "write something first") {
		t.Errorf("empty entry: %d %q, want 422 and the form with its error", rec.Code, rec.Body)
	}
}
