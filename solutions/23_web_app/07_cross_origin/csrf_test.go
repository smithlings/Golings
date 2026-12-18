package crossorigin

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestCrossOrigin(t *testing.T) {
	tests := []struct {
		name          string
		method, path  string
		headers       map[string]string
		wantDeleted   bool
		wantForbidden bool
	}{
		{"same-origin form post", "POST", "/notes/rent/delete",
			map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://notes.example.com"}, true, false},
		{"curl, no browser headers", "POST", "/notes/rent/delete", nil, true, false},
		{"form on another site", "POST", "/notes/rent/delete",
			map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.invalid"}, false, true},
		{"old browser, Origin only", "POST", "/notes/rent/delete",
			map[string]string{"Origin": "https://evil.invalid"}, false, true},
		{"trusted admin site", "POST", "/notes/rent/delete",
			map[string]string{"Sec-Fetch-Site": "same-site", "Origin": adminOrigin}, true, false},
		{"<img src> on another site", "GET", "/notes/rent/delete",
			map[string]string{"Sec-Fetch-Site": "cross-site"}, false, false},
	}
	for _, tc := range tests {
		a := &App{notes: []string{"rent", "groceries"}}
		h, err := a.Routes()
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(tc.method, "https://notes.example.com"+tc.path, nil)
		for k, v := range tc.headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		deleted := !slices.Contains(a.notes, "rent")
		if deleted != tc.wantDeleted {
			t.Errorf("%s: %s %s deleted the note: %v, want %v%s", tc.name, tc.method, tc.path, deleted, tc.wantDeleted, hint(tc.method, tc.wantDeleted))
		}
		switch forbidden := rec.Code == http.StatusForbidden; {
		case tc.wantForbidden && !forbidden:
			t.Errorf("%s: status %d, want 403 Forbidden. Nothing in front of the mux checks where a request came from", tc.name, rec.Code)
		case !tc.wantForbidden && forbidden:
			t.Errorf("%s: status 403, want the request let through", tc.name)
		}
	}
}

// hint explains a wrong delete result.
func hint(method string, wantDeleted bool) string {
	if method == "GET" {
		return ". CrossOriginProtection lets every GET through"
	}
	return ""
}

var (
	formTag  = regexp.MustCompile(`(?i)<form\b[^>]*>`)
	formAttr = regexp.MustCompile(`(?i)\b([a-z-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

func TestListFormPosts(t *testing.T) {
	a := &App{notes: []string{"rent"}}
	h, err := a.Routes()
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/notes", nil))
	body := rec.Body.String()
	// Any <form> tag will do, with its attributes in any order and with
	// others (class, id) beside them.
	ok := false
	for _, tag := range formTag.FindAllString(body, -1) {
		attrs := map[string]string{}
		for _, m := range formAttr.FindAllStringSubmatch(tag, -1) {
			attrs[strings.ToLower(m[1])] = m[2] + m[3]
		}
		if strings.EqualFold(attrs["method"], "post") && attrs["action"] == "/notes/rent/delete" {
			ok = true
		}
	}
	if !ok {
		t.Errorf("GET /notes:\n%s\nwant each note to have a <form> with method post and action /notes/NAME/delete", body)
	}
}
